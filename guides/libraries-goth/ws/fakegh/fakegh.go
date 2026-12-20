// Package fakegh is a stand-in for GitHub's OAuth pages and API, so the
// programs on the page can run with no account and no internet. It answers
// only what Goth's github provider asks for. The behaviour is invented for
// this page, not copied from GitHub.
package fakegh

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
)

// Email is one entry of the list a /user/emails call returns.
type Email struct {
	Email    string `json:"email"`
	Primary  bool   `json:"primary"`
	Verified bool   `json:"verified"`
}

// User is someone with a GitHub account.
type User struct {
	ID          int
	Login       string
	Name        string
	PublicEmail string // empty means "private": /user answers with null
	Emails      []Email
}

// Server is the fake GitHub.
type Server struct {
	*httptest.Server

	mu        sync.Mutex
	users     map[string]User // by login
	current   string          // who clicks "Authorize" next
	cancel    bool            // the user clicks "Cancel" instead
	codesSeen []string        // what the token endpoint received
}

// New starts a fake GitHub that knows these users.
func New(users ...User) *Server {
	s := &Server{users: map[string]User{}}
	for _, u := range users {
		s.users[u.Login] = u
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/login/oauth/authorize", s.authorize)
	mux.HandleFunc("/login/oauth/access_token", s.token)
	mux.HandleFunc("/api/user", s.profile)
	mux.HandleFunc("/api/user/emails", s.emails)
	s.Server = httptest.NewServer(mux)
	return s
}

// SignInAs chooses who clicks "Authorize" next.
func (s *Server) SignInAs(login string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.current, s.cancel = login, false
}

// Cancel makes the next visitor click "Cancel" instead.
func (s *Server) Cancel() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cancel = true
}

// TakeCodes returns the "code" of every request the token endpoint got since
// the last call.
func (s *Server) TakeCodes() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	codes := s.codesSeen
	s.codesSeen = nil
	return codes
}

func (s *Server) AuthURL() string    { return s.URL + "/login/oauth/authorize" }
func (s *Server) TokenURL() string   { return s.URL + "/login/oauth/access_token" }
func (s *Server) ProfileURL() string { return s.URL + "/api/user" }
func (s *Server) EmailsURL() string  { return s.URL + "/api/user/emails" }

// authorize plays the page where the user clicks Authorize or Cancel, then
// sends the browser back to the app's callback.
func (s *Server) authorize(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	login, cancel := s.current, s.cancel
	s.mu.Unlock()

	back, err := url.Parse(r.URL.Query().Get("redirect_uri"))
	if err != nil {
		http.Error(w, "bad redirect_uri", http.StatusBadRequest)
		return
	}
	q := back.Query()
	if cancel {
		q.Set("error", "access_denied")
	} else {
		q.Set("code", "code-for-"+login)
	}
	q.Set("state", r.URL.Query().Get("state"))
	back.RawQuery = q.Encode()
	http.Redirect(w, r, back.String(), http.StatusFound)
}

// token trades a code for an access token: "code-for-x" gives "token-for-x".
func (s *Server) token(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	code := r.PostForm.Get("code")
	s.mu.Lock()
	s.codesSeen = append(s.codesSeen, code)
	s.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	login, ok := strings.CutPrefix(code, "code-for-")
	if !ok {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid_grant"})
		return
	}
	json.NewEncoder(w).Encode(map[string]any{
		"access_token": "token-for-" + login,
		"token_type":   "bearer",
	})
}

func (s *Server) userFor(r *http.Request) (User, bool) {
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer token-for-")
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.users[token]
	return u, ok
}

func (s *Server) profile(w http.ResponseWriter, r *http.Request) {
	u, ok := s.userFor(r)
	if !ok {
		http.Error(w, "bad credentials", http.StatusUnauthorized)
		return
	}
	var email any // null unless the user made it public
	if u.PublicEmail != "" {
		email = u.PublicEmail
	}
	json.NewEncoder(w).Encode(map[string]any{
		"id": u.ID, "login": u.Login, "name": u.Name, "email": email,
	})
}

func (s *Server) emails(w http.ResponseWriter, r *http.Request) {
	u, ok := s.userFor(r)
	if !ok {
		http.Error(w, "bad credentials", http.StatusUnauthorized)
		return
	}
	json.NewEncoder(w).Encode(u.Emails)
}
