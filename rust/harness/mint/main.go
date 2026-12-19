// Command mint prints test credentials made by the Go app's own libraries, so the
// Rust port can be checked against real Go formats:
//
//	mint cookies         golden session cookies for the Rust unit tests
//	mint decode <cookie> decode a cookie with the Go store (cross-check)
//	mint harness <key>   bcrypt hash, session cookie and CSRF cookie+token for the
//	                     parity harness user (SESSION_KEY = <key>)
package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"

	"github.com/gorilla/csrf"

	"rcard/internal/auth"
)

const (
	harnessUserID   = "00000000-0000-4000-8000-0000000000a1"
	harnessPassword = "harness-password-0001"
)

func main() {
	switch {
	case len(os.Args) == 2 && os.Args[1] == "cookies":
		goldenCookies()
	case len(os.Args) == 3 && os.Args[1] == "decode":
		decode(os.Args[2])
	case len(os.Args) == 3 && os.Args[1] == "harness":
		harness(os.Args[2])
	default:
		fmt.Fprintln(os.Stderr, "usage: mint cookies | decode <cookie> | harness <session-key>")
		os.Exit(2)
	}
}

const unitKey = "0123456789abcdef0123456789abcdef-test-key"

func sessionCookie(key, userID string, version int64) string {
	store := auth.InitStore(key)
	r := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	s, _ := store.Get(r, "session")
	s.Values["user_id"] = userID
	s.Values["session_version"] = version
	_ = s.Save(r, w)
	return w.Result().Cookies()[0].Value
}

func goldenCookies() {
	for _, v := range []int64{0, 7, 300} {
		fmt.Printf("%d %s\n", v, sessionCookie(unitKey, "3f1c2b9e-1111-4222-8333-444455556666", v))
	}
}

func decode(cookie string) {
	r := httptest.NewRequest("GET", "/", nil)
	r.AddCookie(&http.Cookie{Name: "session", Value: cookie})
	s, err := auth.InitStore(unitKey).Get(r, "session")
	fmt.Println(err, s.Values["user_id"], s.Values["session_version"])
}

// deriveKey matches cmd/rcard/main.go.
func deriveKey(masterKey, purpose string) []byte {
	mac := hmac.New(sha256.New, []byte(masterKey))
	mac.Write([]byte(purpose))
	return mac.Sum(nil)
}

func harness(key string) {
	hash, err := auth.HashPassword(harnessPassword)
	if err != nil {
		panic(err)
	}
	var token string
	h := csrf.Protect(deriveKey(key, "rcard:csrf:auth"), csrf.Secure(false))(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		token = csrf.Token(r)
	}))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, csrf.PlaintextHTTPRequest(httptest.NewRequest("GET", "/", nil)))
	var csrfCookie string
	for _, c := range w.Result().Cookies() {
		if c.Name == "_gorilla_csrf" {
			csrfCookie = c.Value
		}
	}
	fmt.Printf("USER_ID=%s\nPASSWORD=%s\nPASSWORD_HASH=%s\nSESSION=%s\nCSRF_COOKIE=%s\nCSRF_TOKEN=%s\n",
		harnessUserID, harnessPassword, hash, sessionCookie(key, harnessUserID, 0), csrfCookie, token)
}
