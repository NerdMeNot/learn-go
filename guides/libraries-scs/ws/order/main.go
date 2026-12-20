package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/alexedwards/scs/v2"
)

var sessions = scs.New()

func requireLogin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if sessions.GetInt(r.Context(), "userID") == 0 {
			http.Error(w, "log in first", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// firstLine keeps the server's log to the part that matters: net/http prints a
// whole stack trace for a panic, and we only want the message.
type firstLine struct{}

func (firstLine) Write(p []byte) (int, error) {
	msg := string(p)
	if i := strings.Index(msg, "scs:"); i >= 0 {
		msg = msg[i:]
	}
	line, _, _ := strings.Cut(msg, "\n")
	fmt.Println("server log:", line)
	return len(p), nil
}

func try(name string, h http.Handler) {
	srv := httptest.NewServer(h)
	defer srv.Close()
	srv.Config.ErrorLog = log.New(firstLine{}, "", 0)

	resp, err := http.Get(srv.URL)
	if err != nil {
		fmt.Printf("%s: the client got an error: %v\n", name, errors.Unwrap(err))
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("%s: %d %s\n", name, resp.StatusCode, strings.TrimSpace(string(body)))
}

func main() {
	hello := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "hello")
	})

	// requireLogin looks at the session, but the session isn't loaded yet.
	try("login check outside", requireLogin(sessions.LoadAndSave(hello)))

	// The session is loaded first, then the check runs.
	try("login check inside ", sessions.LoadAndSave(requireLogin(hello)))
}
