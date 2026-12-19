// Command gocookie prints golden session cookies from the Go app's real store,
// so the Rust port can prove it reads and writes the same format.
package main

import (
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"

	"rcard/internal/auth"
)

func main() {
	key := "0123456789abcdef0123456789abcdef-test-key"
	store := auth.InitStore(key)
	if len(os.Args) > 1 { // decode mode: gocookie <cookie>
		r := httptest.NewRequest("GET", "/", nil)
		r.AddCookie(&http.Cookie{Name: "session", Value: os.Args[1]})
		s, err := store.Get(r, "session")
		fmt.Println(err, s.Values["user_id"], s.Values["session_version"])
		return
	}
	for _, v := range []int64{0, 7, 300} {
		r := httptest.NewRequest("GET", "/", nil)
		w := httptest.NewRecorder()
		s, _ := store.Get(r, "session")
		s.Values["user_id"] = "3f1c2b9e-1111-4222-8333-444455556666"
		s.Values["session_version"] = v
		_ = s.Save(r, w)
		c := w.Result().Cookies()[0]
		fmt.Printf("%d %s\n", v, c.Value)
	}
	_ = hex.EncodeToString
}
