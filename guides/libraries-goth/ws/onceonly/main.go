package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"

	"github.com/gorilla/sessions"
	"github.com/markbates/goth"
	"github.com/markbates/goth/gothic"
	"github.com/markbates/goth/providers/github"

	"example.com/gothdemo/fakegh"
)

func main() {
	gh := fakegh.New(
		fakegh.User{ID: 583231, Login: "octocat", Name: "The Octocat", PublicEmail: "octocat@example.com"},
	)
	defer gh.Close()
	gh.SignInAs("octocat")

	gothic.Store = sessions.NewCookieStore([]byte("a-long-random-secret-from-your-config"))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /auth/{provider}", gothic.BeginAuthHandler)
	mux.HandleFunc("GET /auth/{provider}/callback", func(w http.ResponseWriter, r *http.Request) {
		user, err := gothic.CompleteUserAuth(w, r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}
		fmt.Fprintf(w, "welcome %s\n", user.NickName)
	})
	mux.HandleFunc("GET /account", func(w http.ResponseWriter, r *http.Request) {
		// Is this visitor signed in? Nothing here knows.
		if _, err := gothic.GetFromSession("github", r); err != nil {
			http.Error(w, "not signed in: "+err.Error(), http.StatusUnauthorized)
			return
		}
		fmt.Fprintln(w, "your account")
	})
	app := httptest.NewServer(mux)
	defer app.Close()

	goth.UseProviders(github.NewCustomisedURL(
		"my-client-id", "my-client-secret", app.URL+"/auth/github/callback",
		gh.AuthURL(), gh.TokenURL(), gh.ProfileURL(), gh.EmailsURL(),
	))

	jar, _ := cookiejar.New(nil)
	browser := &http.Client{Jar: jar}
	appURL, _ := url.Parse(app.URL)

	// show visits a URL and prints what came back. It returns the address
	// the browser ended up on, after any redirects.
	show := func(label, target string) string {
		resp, err := browser.Get(target)
		if err != nil {
			panic(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		fmt.Printf("%-30s %d %s", label, resp.StatusCode, body)
		fmt.Printf("%-30s cookies in the browser: %d\n", "", len(jar.Cookies(appURL)))
		return resp.Request.URL.String()
	}

	callback := show("sign in", app.URL+"/auth/github")
	show("open /account", app.URL+"/account")
	show("reload the callback page", callback)
}
