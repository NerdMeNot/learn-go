package main

import (
	"encoding/gob"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"

	"github.com/alexedwards/scs/v2"
)

type User struct {
	Name string
	Role string
}

type Account struct {
	Email string
	admin bool
}

var sessions = scs.New()

func main() {
	// Account is registered with gob from the start. User, on purpose, is not.
	gob.Register(Account{})

	sessions.ErrorFunc = func(w http.ResponseWriter, r *http.Request, err error) {
		fmt.Println("scs error:", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /user", func(w http.ResponseWriter, r *http.Request) {
		sessions.Put(r.Context(), "user", User{Name: "ada", Role: "admin"})
		fmt.Fprintln(w, "saved a User")
	})
	mux.HandleFunc("POST /account", func(w http.ResponseWriter, r *http.Request) {
		sessions.Put(r.Context(), "account", Account{Email: "ada@example.com", admin: true})
		fmt.Fprintln(w, "saved an Account with admin: true")
	})
	mux.HandleFunc("GET /account", func(w http.ResponseWriter, r *http.Request) {
		a, ok := sessions.Get(r.Context(), "account").(Account)
		fmt.Fprintf(w, "read back: ok=%v email=%q admin=%v\n", ok, a.Email, a.admin)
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

	do("POST", "/user")

	fmt.Println("-- now registering User, as the README says --")
	gob.Register(User{})
	do("POST", "/user")

	do("POST", "/account")
	do("GET", "/account")
}
