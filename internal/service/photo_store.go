package service

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// PhotoStoreMaxBytes bounds one uploaded card photo. The scanner sends the JPEG
// it already prepared (max 1800 px edge), which stays well below this limit.
const PhotoStoreMaxBytes int64 = 6 << 20

// photoSegmentPattern accepts the identifiers the store puts into a path: user
// and portfolio ids are UUIDs, staged ids are hex tokens.
var photoSegmentPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// PhotoStore keeps the photos collectors take of their own cards. Files live
// outside the database so a large collection does not bloat backups, and the
// path stored in portfolio.photo_path is always relative to Dir.
type PhotoStore struct {
	Dir string
	// erased holds the ids of deleted accounts; see EraseUser.
	erased sync.Map
}

// NewPhotoStore prepares the photo directory. A blank directory disables the
// store: scans then simply run without attaching a photo.
func NewPhotoStore(dir string) *PhotoStore {
	trimmed := strings.TrimSpace(dir)
	if trimmed == "" {
		return &PhotoStore{}
	}
	if err := os.MkdirAll(trimmed, 0700); err != nil { // #nosec G301 - contains private user photos
		return &PhotoStore{}
	}
	// Finish account deletions whose file cleanup failed (see EraseUser).
	leftovers, _ := filepath.Glob(filepath.Join(trimmed, "trash", "*"+erasedSuffix))
	for _, leftover := range leftovers {
		_ = os.RemoveAll(leftover)
	}
	return &PhotoStore{Dir: trimmed}
}

// erasedSuffix marks a trash directory whose account deletion committed. A
// photo path segment cannot contain a dot, so it never collides with an id.
const erasedSuffix = ".deleted"

// TrashUser moves an account's photos aside before its deletion commits. The
// move is undone with restore when the deletion fails, so a surviving account
// keeps its photos; EraseUser removes them once the deletion committed.
func (s *PhotoStore) TrashUser(userID string) (restore func(), err error) {
	if !s.Enabled() {
		return func() {}, nil
	}
	if !photoSegmentPattern.MatchString(userID) {
		return nil, errors.New("photo store: invalid identifier")
	}
	trash := filepath.Join(s.Dir, "trash", userID)
	var moved [][2]string
	restore = func() {
		for _, move := range moved {
			_ = os.Rename(move[1], move[0])
		}
	}
	for _, kind := range []string{"items", "staging"} {
		from, to := filepath.Join(s.Dir, kind, userID), filepath.Join(trash, kind)
		if _, err := os.Stat(from); errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err := os.MkdirAll(trash, 0700); err != nil { // #nosec G301 - private user photos
			restore()
			return nil, err
		}
		if err := os.Rename(from, to); err != nil {
			restore()
			return nil, err
		}
		moved = append(moved, [2]string{from, to})
	}
	return restore, nil
}

// Enabled reports whether photos can be stored.
func (s *PhotoStore) Enabled() bool {
	return s != nil && strings.TrimSpace(s.Dir) != ""
}

// imageExtension validates the image bytes and returns the file extension.
// Only the formats the scanner accepts are stored.
func imageExtension(data []byte) (string, error) {
	switch http.DetectContentType(data) {
	case "image/jpeg":
		return ".jpg", nil
	case "image/png":
		return ".png", nil
	case "image/webp":
		return ".webp", nil
	default:
		return "", errors.New("photo store: unsupported image format")
	}
}


// Stage writes a scan photo that is not yet attached to a portfolio item. The
// returned token is passed back by the client when the card is saved.
func (s *PhotoStore) Stage(userID, token string, data []byte) (string, error) {
	if !s.Enabled() {
		return "", errors.New("photo store: disabled")
	}
	if !photoSegmentPattern.MatchString(userID) || !photoSegmentPattern.MatchString(token) {
		return "", errors.New("photo store: invalid identifier")
	}
	if len(data) == 0 || int64(len(data)) > PhotoStoreMaxBytes {
		return "", fmt.Errorf("photo store: photo must be between 1 and %d bytes", PhotoStoreMaxBytes)
	}
	extension, err := imageExtension(data)
	if err != nil {
		return "", err
	}
	directory := filepath.Join(s.Dir, "staging", userID)
	if err := os.MkdirAll(directory, 0700); err != nil { // #nosec G301 - private user photos
		return "", err
	}
	relative := filepath.ToSlash(filepath.Join("staging", userID, token+extension))
	path, err := s.Path(relative)
	if err != nil {
		return "", err
	}
	// Validated identifiers only, so the target stays inside the staging tree.
	if err := os.WriteFile(path, data, 0600); err != nil { // #nosec G306,G703 - path validated above
		return "", err
	}
	if err := s.dropIfErased(userID); err != nil {
		return "", err
	}
	s.cleanupStaging(directory)
	return token, nil
}

// findStaged returns the staged photo of one token.
func (s *PhotoStore) findStaged(userID, token string) (string, error) {
	if !photoSegmentPattern.MatchString(userID) || !photoSegmentPattern.MatchString(token) {
		return "", errors.New("photo store: invalid identifier")
	}
	matches, err := filepath.Glob(filepath.Join(s.Dir, "staging", userID, token+".*"))
	if err != nil {
		return "", err
	}
	for _, match := range matches {
		if _, err := imageExtension(mustReadPrefix(match)); err == nil {
			return match, nil
		}
	}
	return "", os.ErrNotExist
}

// mustReadPrefix reads enough bytes to sniff the image type.
func mustReadPrefix(path string) []byte {
	file, err := os.Open(path) // #nosec G304 - caller built the path from validated segments
	if err != nil {
		return nil
	}
	defer func() { _ = file.Close() }()
	buffer := make([]byte, 512)
	read, err := file.Read(buffer)
	if err != nil {
		return nil
	}
	return buffer[:read]
}

// Promote turns a staged photo into the permanent photo of a portfolio item.
// The token is the value Stage returned; the staged file always lives in the
// caller's own staging directory, so one user cannot claim another's photo.
func (s *PhotoStore) Promote(userID, token, itemID string) (string, error) {
	if !s.Enabled() {
		return "", errors.New("photo store: disabled")
	}
	if !photoSegmentPattern.MatchString(userID) || !photoSegmentPattern.MatchString(itemID) {
		return "", errors.New("photo store: invalid identifier")
	}
	stagedPath, err := s.findStaged(userID, token)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(stagedPath) // #nosec G304 - path built from validated segments
	if err != nil {
		return "", err
	}
	extension, err := imageExtension(data)
	if err != nil {
		return "", err
	}
	directory := filepath.Join(s.Dir, "items", userID)
	if err := os.MkdirAll(directory, 0700); err != nil { // #nosec G301 - private user photos
		return "", err
	}
	relative := filepath.ToSlash(filepath.Join("items", userID, itemID+extension))
	path, err := s.Path(relative)
	if err != nil {
		return "", err
	}
	// The destination is built from validated identifiers and checked by Path
	// (no separators, no ".."), so it cannot leave the photo directory.
	if err := os.WriteFile(path, data, 0600); err != nil { // #nosec G306,G703 - path validated above
		return "", err
	}
	if err := s.dropIfErased(userID); err != nil {
		return "", err
	}
	// The staged copy is only a cache; a failure to delete it is not fatal.
	_ = os.Remove(stagedPath)
	return relative, nil
}

// Path resolves a stored relative path, refusing anything outside Dir.
func (s *PhotoStore) Path(relative string) (string, error) {
	if !s.Enabled() {
		return "", errors.New("photo store: disabled")
	}
	cleaned := filepath.Clean(strings.TrimSpace(relative))
	if cleaned == "" || cleaned == "." || filepath.IsAbs(cleaned) || filepath.VolumeName(cleaned) != "" ||
		strings.HasPrefix(cleaned, "..") || os.IsPathSeparator(cleaned[0]) ||
		strings.HasPrefix(filepath.ToSlash(cleaned), "/") {
		return "", errors.New("photo store: invalid path")
	}
	root := filepath.Clean(s.Dir)
	full := filepath.Join(root, cleaned)
	if full != root && !strings.HasPrefix(full, root+string(os.PathSeparator)) {
		return "", errors.New("photo store: path escapes the photo directory")
	}
	return full, nil
}

// Read returns the stored photo bytes.
func (s *PhotoStore) Read(relative string) ([]byte, error) {
	path, err := s.Path(relative)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(path) // #nosec G304 - path validated by Path
}

// Remove deletes a stored photo, ignoring an already missing file.
func (s *PhotoStore) Remove(relative string) error {
	if !s.Enabled() || strings.TrimSpace(relative) == "" {
		return nil
	}
	path, err := s.Path(relative)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// RemoveUser deletes every stored and staged photo of an account.
func (s *PhotoStore) RemoveUser(userID string) error {
	if !s.Enabled() {
		return nil
	}
	if !photoSegmentPattern.MatchString(userID) {
		return errors.New("photo store: invalid identifier")
	}
	return errors.Join(
		os.RemoveAll(filepath.Join(s.Dir, "items", userID)),
		os.RemoveAll(filepath.Join(s.Dir, "staging", userID)),
	)
}

// EraseUser removes the trashed photos of a deleted account and refuses later
// writes for it, so a request admitted before the deletion cannot leave a
// photo behind. shortcut: the fence lives in this process, add a shared marker
// when more than one instance serves the same photo directory.
func (s *PhotoStore) EraseUser(userID string) error {
	if s == nil {
		return nil
	}
	s.erased.Store(userID, struct{}{})
	if !s.Enabled() {
		return nil
	}
	if !photoSegmentPattern.MatchString(userID) {
		return errors.New("photo store: invalid identifier")
	}
	// Marked first: if removal fails now, the next start finishes it.
	trash := filepath.Join(s.Dir, "trash", userID)
	markErr := os.Rename(trash, trash+erasedSuffix)
	if errors.Is(markErr, os.ErrNotExist) {
		markErr = nil
	}
	return errors.Join(markErr, os.RemoveAll(trash+erasedSuffix), os.RemoveAll(trash), s.RemoveUser(userID))
}

// dropIfErased undoes a write that raced with EraseUser.
func (s *PhotoStore) dropIfErased(userID string) error {
	if _, erased := s.erased.Load(userID); !erased {
		return nil
	}
	_ = s.RemoveUser(userID)
	return errors.New("photo store: account deleted")
}

// maxStagedPhotos is how many not yet attached scan photos one account keeps.
const maxStagedPhotos = 20

// cleanupStaging drops staged photos the client never attached.
func (s *PhotoStore) cleanupStaging(directory string) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return
	}
	type stagedFile struct {
		name     string
		modified time.Time
	}
	files := make([]stagedFile, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if info, err := entry.Info(); err == nil {
			files = append(files, stagedFile{entry.Name(), info.ModTime()})
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].modified.After(files[j].modified) })
	cutoff := time.Now().Add(-2 * time.Hour)
	for index, file := range files {
		// The count cap bounds disk use: age alone lets one account stage
		// gigabytes of aborted scans inside the two-hour window.
		if index >= maxStagedPhotos || file.modified.Before(cutoff) {
			_ = os.Remove(filepath.Join(directory, file.name))
		}
	}
}
