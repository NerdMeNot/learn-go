package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"

	"github.com/alexedwards/scs/v2"
)

var sessions = scs.New()

// Our "database" of roles. An admin can change it at any time.
var roles = map[int]string{1: "admin"}

func main() {
	mux := http.NewServeMux()

	// Login remembers who you are AND what you may do.
	mux.HandleFunc("POST /login", func(w http.ResponseWriter, r *http.Request) {
		sessions.RenewToken(r.Context())
		sessions.Put(r.Context(), "userID", 1)
		sessions.Put(r.Context(), "role", roles[1])
		fmt.Fprintln(w, "logged in as user 1")
	})

	// Version A trusts the role that login copied into the session.
	mux.HandleFunc("GET /a/admin", func(w http.ResponseWriter, r *http.Request) {
		if sessions.GetString(r.Context(), "role") != "admin" {
			http.Error(w, "no", http.StatusForbidden)
			return
		}
		fmt.Fprintln(w, "welcome, admin")
	})

	// Version B keeps only the id in the session and looks the role up every time.
	mux.HandleFunc("GET /b/admin", func(w http.ResponseWriter, r *http.Request) {
		if roles[sessions.GetInt(r.Context(), "userID")] != "admin" {
			http.Error(w, "no", http.StatusForbidden)
			return
		}
		fmt.Fprintln(w, "welcome, admin")
	})

	srv := httptest.NewServer(sessions.LoadAndSave(mux))
	defer srv.Close()

	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}
	do := func(method, path string) {
		req, _ := http.NewRequest(method, srv.URL+path, nil)
		resp, err := client.Do(req)
		if err != nil {
			fmt.Println(err)
			return
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		fmt.Printf("%-14s %d %s\n", method+" "+path, resp.StatusCode, strings.TrimSpace(string(body)))
	}

	do("POST", "/login")
	do("GET", "/a/admin")
	do("GET", "/b/admin")

	fmt.Println("-- someone changes user 1 to a viewer --")
	roles[1] = "viewer"

	do("GET", "/a/admin")
	do("GET", "/b/admin")
}
