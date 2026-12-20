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
	// A stand-in for GitHub, so this runs with no account (see fakegh).
	gh := fakegh.New(
		fakegh.User{ID: 583231, Login: "octocat", Name: "The Octocat", PublicEmail: "octocat@example.com"},
		fakegh.User{ID: 4242, Login: "mallory", Name: "Mallory", PublicEmail: "mallory@example.com"},
	)
	defer gh.Close()

	// The cookie that carries a sign-in while the user is away at GitHub.
	gothic.Store = sessions.NewCookieStore([]byte("a-long-random-secret-from-your-config"))

	// Goth tells you who this is. What they may do is up to you.
	allowed := map[string]bool{"583231": true} // GitHub user IDs

	mux := http.NewServeMux()
	mux.HandleFunc("GET /auth/{provider}", gothic.BeginAuthHandler)
	mux.HandleFunc("GET /auth/{provider}/callback", func(w http.ResponseWriter, r *http.Request) {
		user, err := gothic.CompleteUserAuth(w, r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}
		if !allowed[user.UserID] {
			http.Error(w, user.NickName+" is signed in, but not on the list", http.StatusForbidden)
			return
		}
		fmt.Fprintf(w, "welcome %s (provider=%s id=%s email=%s token=%v)\n",
			user.NickName, user.Provider, user.UserID, user.Email, user.AccessToken != "")
	})
	app := httptest.NewServer(mux)
	defer app.Close()

	goth.UseProviders(github.NewCustomisedURL(
		"my-client-id", "my-client-secret", app.URL+"/auth/github/callback",
		gh.AuthURL(), gh.TokenURL(), gh.ProfileURL(), gh.EmailsURL(),
		"read:user",
	))

	for _, login := range []string{"octocat", "mallory"} {
		gh.SignInAs(login)
		jar, _ := cookiejar.New(nil)
		browser := &http.Client{Jar: jar}

		resp, err := browser.Get(app.URL + "/auth/github") // the "Sign in with GitHub" link
		if err != nil {
			panic(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		fmt.Printf("%s: %d %s", login, resp.StatusCode, body)
	}
}
