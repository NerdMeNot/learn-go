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
	gh := fakegh.New(
		fakegh.User{ID: 583231, Login: "octocat", Name: "The Octocat", PublicEmail: "octocat@example.com"},
	)
	defer gh.Close()

	gothic.Store = sessions.NewCookieStore([]byte("a-long-random-secret-from-your-config"))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /auth/{provider}", gothic.BeginAuthHandler)
	// As the README's example does it: straight into CompleteUserAuth.
	mux.HandleFunc("GET /v1/auth/{provider}/callback", func(w http.ResponseWriter, r *http.Request) {
		user, err := gothic.CompleteUserAuth(w, r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}
		fmt.Fprintf(w, "welcome %s\n", user.NickName)
	})
	// Look at what the provider sent back first.
	mux.HandleFunc("GET /v2/auth/{provider}/callback", func(w http.ResponseWriter, r *http.Request) {
		if e := r.URL.Query().Get("error"); e != "" {
			http.Error(w, "sign-in cancelled ("+e+")", http.StatusUnauthorized)
			return
		}
		user, err := gothic.CompleteUserAuth(w, r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}
		fmt.Fprintf(w, "welcome %s\n", user.NickName)
	})
	app := httptest.NewServer(mux)
	defer app.Close()

	for _, version := range []string{"v1", "v2"} {
		goth.UseProviders(github.NewCustomisedURL(
			"my-client-id", "my-client-secret", app.URL+"/"+version+"/auth/github/callback",
			gh.AuthURL(), gh.TokenURL(), gh.ProfileURL(), gh.EmailsURL(),
		))
		gh.Cancel() // the user clicks "Cancel" on GitHub's page

		jar, _ := cookiejar.New(nil)
		resp, err := (&http.Client{Jar: jar}).Get(app.URL + "/auth/github")
		if err != nil {
			panic(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		fmt.Printf("%s: %d %s", version, resp.StatusCode, body)
		fmt.Printf("%s: codes the token endpoint received: %q\n", version, gh.TakeCodes())
	}
}
