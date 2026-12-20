package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"time"

	"github.com/alexedwards/scs/v2"
)

var sessions *scs.SessionManager

// Our "database": who has which id, and what each id is allowed to do.
var ids = map[string]int{"ada": 1, "bob": 2}
var roles = map[int]string{1: "admin", 2: "viewer"}

// userID is 0 when nobody is logged in, so real ids start at 1.
func userID(r *http.Request) int {
	return sessions.GetInt(r.Context(), "userID")
}

func requireLogin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if userID(r) == 0 {
			http.Error(w, "log in first", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func requireRole(role string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if roles[userID(r)] != role {
			http.Error(w, "you need to be "+role, http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func login(w http.ResponseWriter, r *http.Request) {
	id, ok := ids[r.FormValue("user")]
	if !ok {
		http.Error(w, "no such user", http.StatusUnauthorized)
		return
	}
	if err := sessions.RenewToken(r.Context()); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	sessions.Put(r.Context(), "userID", id)
	fmt.Fprintln(w, "hello", r.FormValue("user"))
}

func logout(w http.ResponseWriter, r *http.Request) {
	sessions.Destroy(r.Context())
	fmt.Fprintln(w, "bye")
}

func main() {
	sessions = scs.New()
	sessions.Lifetime = 12 * time.Hour

	mux := http.NewServeMux()
	mux.HandleFunc("POST /login", login)
	mux.HandleFunc("POST /logout", logout)
	mux.Handle("GET /admin", requireLogin(requireRole("admin", http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) { fmt.Fprintln(w, "the secret admin page") }))))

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
		fmt.Printf("%-20s %d %s\n", method+" "+path, resp.StatusCode, strings.TrimSpace(string(body)))
		for _, c := range resp.Cookies() {
			fmt.Printf("  cookie %q: %d chars, HttpOnly=%v, Secure=%v, SameSite=%v\n",
				c.Name, len(c.Value), c.HttpOnly, c.Secure, c.SameSite == http.SameSiteLaxMode)
		}
	}

	do("GET", "/admin")
	do("POST", "/login?user=bob")
	do("GET", "/admin")
	do("POST", "/login?user=ada")
	do("GET", "/admin")
	do("POST", "/logout")
	do("GET", "/admin")

	u, _ := url.Parse(srv.URL)
	fmt.Println("cookies left in the jar:", len(jar.Cookies(u)))
}
