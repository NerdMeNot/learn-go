package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"

	"github.com/gorilla/sessions"
	"github.com/markbates/goth"
	"github.com/markbates/goth/gothic"
	"github.com/markbates/goth/providers/github"

	"example.com/gothdemo/fakegh"
)

func main() {
	// Both keep their email private: the stand-in's /user answers with null,
	// and only /user/emails has it.
	gh := fakegh.New(
		fakegh.User{ID: 1, Login: "carol", Name: "Carol", Emails: []fakegh.Email{
			{Email: "carol@example.com", Primary: true, Verified: true},
		}},
		fakegh.User{ID: 2, Login: "dave", Name: "Dave", Emails: []fakegh.Email{
			{Email: "dave@example.com", Primary: true, Verified: false},
		}},
	)
	defer gh.Close()

	gothic.Store = sessions.NewCookieStore([]byte("a-long-random-secret-from-your-config"))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /auth/{provider}", gothic.BeginAuthHandler)
	mux.HandleFunc("GET /auth/{provider}/callback", func(w http.ResponseWriter, r *http.Request) {
		user, err := gothic.CompleteUserAuth(w, r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}
		fmt.Fprintf(w, "signed in as %s, email=%q\n", user.NickName, user.Email)
	})
	app := httptest.NewServer(mux)
	defer app.Close()

	try := func(login string, scopes ...string) {
		// Providers are keyed by name, so this replaces the one before it.
		goth.UseProviders(github.NewCustomisedURL(
			"my-client-id", "my-client-secret", app.URL+"/auth/github/callback",
			gh.AuthURL(), gh.TokenURL(), gh.ProfileURL(), gh.EmailsURL(),
			scopes...,
		))
		gh.SignInAs(login)
		jar, _ := cookiejar.New(nil)
		resp, err := (&http.Client{Jar: jar}).Get(app.URL + "/auth/github")
		if err != nil {
			panic(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		fmt.Printf("%-5s scopes=%-14q %d %s", login, scopes, resp.StatusCode, body)
	}

	try("carol", "read:user")
	try("carol", "user:email")
	try("dave", "user:email")
}
