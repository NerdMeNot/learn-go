// OAuth2 clients with golang.org/x/oauth2 against a small authorization server run with
// httptest: the client-credentials flow, and the authorization-code flow with PKCE.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"sync"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/clientcredentials"
)

func main() {
	srv := newAuthServer()
	defer srv.Close()
	ctx := context.Background()

	fmt.Println("== client credentials (service to service)")
	cc := clientcredentials.Config{
		ClientID:     "reports",
		ClientSecret: "s3cret",
		TokenURL:     srv.URL + "/token",
		Scopes:       []string{"read"},
	}
	client := cc.Client(ctx) // an *http.Client that adds the token to every request
	for range 3 {
		fmt.Println("GET /api:", get(client, srv.URL+"/api"))
	}
	fmt.Println("token requests:", tokenRequests())

	bad := clientcredentials.Config{ClientID: "reports", ClientSecret: "wrong", TokenURL: srv.URL + "/token"}
	_, err := bad.Token(ctx)
	fmt.Println("wrong secret:", err)

	fmt.Println("== authorization code with PKCE (a user signs in)")
	conf := oauth2.Config{
		ClientID:    "web",
		Endpoint:    oauth2.Endpoint{AuthURL: srv.URL + "/authorize", TokenURL: srv.URL + "/token"},
		RedirectURL: "https://app.example.com/callback",
		Scopes:      []string{"profile"},
	}
	verifier := oauth2.GenerateVerifier() // kept by the app, never sent to the browser
	state := oauth2.GenerateVerifier()    // any unguessable value; checked on the way back
	authURL := conf.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier))
	u, _ := url.Parse(authURL)
	fmt.Println("the browser is sent to /authorize with:", slices.Sorted(maps.Keys(u.Query())))

	// The user signs in and the server redirects the browser back with a code.
	code := signIn(authURL, state)
	tok, err := conf.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		panic(err)
	}
	fmt.Println("exchange with the verifier:", tok.TokenType, "token, valid:", tok.Valid())
	fmt.Println("GET /api:", get(conf.Client(ctx, tok), srv.URL+"/api"))

	// Someone who intercepted a code but not the verifier cannot use it.
	stolen := signIn(conf.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier)), state)
	_, err = conf.Exchange(ctx, stolen, oauth2.VerifierOption(oauth2.GenerateVerifier()))
	fmt.Println("exchange with another verifier:", err)
}

// signIn plays the browser: it follows the authorization URL and returns the code from the
// redirect, after checking that the state came back unchanged.
func signIn(authURL, state string) string {
	noFollow := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := noFollow.Get(authURL)
	if err != nil {
		panic(err)
	}
	resp.Body.Close()
	back, _ := url.Parse(resp.Header.Get("Location"))
	if back.Query().Get("state") != state {
		panic("state does not match")
	}
	return back.Query().Get("code")
}

func get(c *http.Client, u string) string {
	resp, err := c.Get(u)
	if err != nil {
		return err.Error()
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.Status + " " + string(b)
}

// ---- a minimal authorization server, enough for this program and no more

var (
	mu        sync.Mutex
	tokenReqs int
	codes     = map[string]string{} // code -> PKCE challenge
	nextCode  int
)

func tokenRequests() int { mu.Lock(); defer mu.Unlock(); return tokenReqs }

func newAuthServer() *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /authorize", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("code_challenge_method") != "S256" {
			http.Error(w, "PKCE required", http.StatusBadRequest)
			return
		}
		mu.Lock()
		nextCode++
		code := fmt.Sprintf("code-%d", nextCode)
		codes[code] = q.Get("code_challenge")
		mu.Unlock()
		http.Redirect(w, r, q.Get("redirect_uri")+"?code="+code+"&state="+url.QueryEscape(q.Get("state")), http.StatusFound)
	})
	mux.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		tokenReqs++
		r.ParseForm()
		switch r.Form.Get("grant_type") {
		case "client_credentials":
			id, secret, _ := r.BasicAuth()
			if id != "reports" || secret != "s3cret" {
				oauthError(w, "invalid_client", "unknown client or wrong secret")
				return
			}
		case "authorization_code":
			challenge, ok := codes[r.Form.Get("code")]
			delete(codes, r.Form.Get("code")) // a code is used once
			sum := sha256.Sum256([]byte(r.Form.Get("code_verifier")))
			if !ok || base64.RawURLEncoding.EncodeToString(sum[:]) != challenge {
				oauthError(w, "invalid_grant", "code_verifier does not match")
				return
			}
		default:
			oauthError(w, "unsupported_grant_type", "")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"access_token": "at-123", "token_type": "Bearer", "expires_in": 3600})
	})
	mux.HandleFunc("GET /api", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer at-123" {
			http.Error(w, "no token", http.StatusUnauthorized)
			return
		}
		fmt.Fprint(w, "hello")
	})
	return httptest.NewServer(mux)
}

func oauthError(w http.ResponseWriter, code, desc string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(map[string]string{"error": code, "error_description": desc})
}
