package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"

	"github.com/alexedwards/scs/v2"
)

var sessions = scs.New()

func main() {
	mux := http.NewServeMux()

	// Any visit gets a session, so every visitor has a cookie before they log in.
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		sessions.Put(r.Context(), "visited", true)
		fmt.Fprintln(w, "welcome, stranger")
	})
	mux.HandleFunc("POST /login-plain", func(w http.ResponseWriter, r *http.Request) {
		sessions.Put(r.Context(), "user", "ada")
		fmt.Fprintln(w, "ada is in")
	})
	mux.HandleFunc("POST /login-renew", func(w http.ResponseWriter, r *http.Request) {
		if err := sessions.RenewToken(r.Context()); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		sessions.Put(r.Context(), "user", "ada")
		fmt.Fprintln(w, "ada is in")
	})
	mux.HandleFunc("GET /whoami", func(w http.ResponseWriter, r *http.Request) {
		if u := sessions.GetString(r.Context(), "user"); u != "" {
			fmt.Fprintln(w, "you are", u)
			return
		}
		fmt.Fprintln(w, "you are nobody")
	})

	srv := httptest.NewServer(sessions.LoadAndSave(mux))
	defer srv.Close()
	u, _ := url.Parse(srv.URL)

	call := func(c *http.Client, method, path string) string {
		req, _ := http.NewRequest(method, srv.URL+path, nil)
		resp, err := c.Do(req)
		if err != nil {
			return err.Error()
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return strings.TrimSpace(string(body))
	}

	for _, loginPath := range []string{"/login-plain", "/login-renew"} {
		fmt.Println("==", loginPath)

		// The attacker visits the site and gets a session cookie.
		attackerJar, _ := cookiejar.New(nil)
		attacker := &http.Client{Jar: attackerJar}
		call(attacker, "GET", "/")

		// Planting that cookie in the victim's browser is NOT shown here: it
		// takes a separate hole (XSS, a cookie set from a sibling subdomain).
		// We copy it over by hand and take it from there.
		victimJar, _ := cookiejar.New(nil)
		victimJar.SetCookies(u, attackerJar.Cookies(u))
		victim := &http.Client{Jar: victimJar}

		fmt.Println("victim logs in:  ", call(victim, "POST", loginPath))
		fmt.Println("attacker asks:   ", call(attacker, "GET", "/whoami"))
	}
}
