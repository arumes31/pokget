// Command mint prints test credentials made by the Go app's own libraries, so the
// Rust port can be checked against real Go formats:
//
//	mint cookies         golden session cookies for the Rust unit tests
//	mint decode <cookie> decode a cookie with the Go store (cross-check)
//	mint harness <key>   bcrypt hash, session cookie and CSRF cookie+token for the
//	                     parity harness user (SESSION_KEY = <key>)
package main

import (
	"bufio"
	"crypto/hmac"
	"encoding/json"
	"html/template"
	"strings"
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
	case len(os.Args) == 2 && os.Args[1] == "render":
		render()
	case len(os.Args) == 3 && os.Args[1] == "harness":
		harness(os.Args[2])
	default:
		fmt.Fprintln(os.Stderr, "usage: mint cookies | decode <cookie> | render < cases.jsonl | harness <session-key>")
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

// render runs {"t": template, "d": data} lines through html/template and prints
// them back with "out" (or "err"), the oracle for the Rust template engine.
func render() {
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 1<<20), 1<<20)
	out := json.NewEncoder(os.Stdout)
	out.SetEscapeHTML(false)
	for in.Scan() {
		var c struct {
			T string          `json:"t"`
			D json.RawMessage `json:"d"`
			Out string        `json:"out,omitempty"`
			Err string        `json:"err,omitempty"`
		}
		dec := json.NewDecoder(strings.NewReader(in.Text()))
		dec.UseNumber()
		if err := dec.Decode(&c); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var data any
		d := json.NewDecoder(strings.NewReader(string(c.D)))
		d.UseNumber()
		_ = d.Decode(&data)
		var b strings.Builder
		t, err := template.New("t").Parse(c.T)
		if err == nil {
			err = t.Execute(&b, numbers(data))
		}
		c.Out = b.String()
		if err != nil {
			c.Err = err.Error()
		}
		_ = out.Encode(c)
	}
}

// numbers turns json.Number into int64 or float64 the way handlers pass them.
func numbers(v any) any {
	switch x := v.(type) {
	case json.Number:
		if i, err := x.Int64(); err == nil {
			return i
		}
		f, _ := x.Float64()
		return f
	case map[string]any:
		for k, e := range x {
			x[k] = numbers(e)
		}
	case []any:
		for i, e := range x {
			x[i] = numbers(e)
		}
	}
	return v
}
