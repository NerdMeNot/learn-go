package main

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"

	"github.com/gorilla/securecookie"
	"github.com/markbates/goth"
	"github.com/markbates/goth/gothic"
	"github.com/markbates/goth/providers/github"

	"example.com/gothdemo/fakegh"
)

func main() {
	gh := fakegh.New(
		fakegh.User{ID: 4242, Login: "mallory", Name: "Mallory", PublicEmail: "mallory@example.com"},
	)
	defer gh.Close()

	// No gothic.Store here: Goth's default cookie store, keyed from $SESSION_SECRET.
	mux := http.NewServeMux()
	mux.HandleFunc("GET /auth/{provider}", gothic.BeginAuthHandler)
	mux.HandleFunc("GET /auth/{provider}/callback", func(w http.ResponseWriter, r *http.Request) {
		user, err := gothic.CompleteUserAuth(w, r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}
		fmt.Fprintf(w, "signed in as %s\n", user.NickName)
	})
	app := httptest.NewServer(mux)
	defer app.Close()

	goth.UseProviders(github.NewCustomisedURL(
		"my-client-id", "my-client-secret", app.URL+"/auth/github/callback",
		gh.AuthURL(), gh.TokenURL(), gh.ProfileURL(), gh.EmailsURL(),
	))

	fmt.Printf("SESSION_SECRET set: %v\n", os.Getenv("SESSION_SECRET") != "")

	// 1. Press "Sign in with GitHub" and look at the cookie that comes back.
	noFollow := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	resp, err := noFollow.Get(app.URL + "/auth/github")
	if err != nil {
		panic(err)
	}
	resp.Body.Close()
	fmt.Println("begin:", resp.StatusCode)
	for _, c := range resp.Cookies() {
		fmt.Printf("cookie %s: Path=%s MaxAge=%d HttpOnly=%v Secure=%v SameSite=%d\n",
			c.Name, c.Path, c.MaxAge, c.HttpOnly, c.Secure, c.SameSite)
	}

	// 2. A visitor who never went near GitHub writes a cookie of their own,
	// signed with an empty key, that says "this session already has a token".
	session := `{"AuthURL":"https://github.example/authorize?state=x","AccessToken":"token-for-mallory"}`
	var packed bytes.Buffer
	zw := gzip.NewWriter(&packed)
	zw.Write([]byte(session))
	zw.Close()
	value, err := securecookie.New([]byte(""), nil).Encode(gothic.SessionName,
		map[interface{}]interface{}{"github": packed.String()})
	if err != nil {
		panic(err)
	}

	req, _ := http.NewRequest("GET", app.URL+"/auth/github/callback?state=x", nil)
	req.AddCookie(&http.Cookie{Name: gothic.SessionName, Value: value})
	resp, err = noFollow.Do(req)
	if err != nil {
		panic(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Printf("forged cookie: %d %s", resp.StatusCode, body)
}
