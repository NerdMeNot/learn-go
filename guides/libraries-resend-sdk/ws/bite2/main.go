package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"time"

	"github.com/resend/resend-go/v4"
)

// standIn plays a sending API whose first answer is slow. It accepts every
// email the moment it arrives, then takes 300ms to say so. Like Resend's API
// as documented, it treats a repeated Idempotency-Key as the same email.
type standIn struct {
	mu    sync.Mutex
	sent  int
	byKey map[string]string
	keys  []string
}

func (s *standIn) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Idempotency-Key")
	s.mu.Lock()
	s.keys = append(s.keys, key)
	first := len(s.keys) == 1
	id, seen := s.byKey[key]
	if key == "" || !seen {
		s.sent++
		id = fmt.Sprintf("email-%d", s.sent)
		if key != "" {
			s.byKey[key] = id
		}
	}
	s.mu.Unlock()

	if first {
		select {
		case <-time.After(300 * time.Millisecond):
		case <-r.Context().Done():
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"id": id})
}

func run(title, key string) {
	fmt.Println(title)
	api := &standIn{byKey: map[string]string{}}
	srv := httptest.NewServer(api)
	defer srv.Close()

	client := resend.NewClient("re_stand_in_key")
	client.BaseURL, _ = url.Parse(srv.URL + "/")
	email := &resend.SendEmailRequest{
		From:    "Acme <hello@acme.example>",
		To:      []string{"ada@example.com"},
		Subject: "Welcome to Acme",
		Text:    "Glad you're here.",
	}

	for attempt := 1; attempt <= 2; attempt++ {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		var sent *resend.SendEmailResponse
		var err error
		if key == "" {
			sent, err = client.Emails.SendWithContext(ctx, email)
		} else {
			sent, err = client.Emails.SendWithOptions(ctx, email, &resend.SendEmailOptions{IdempotencyKey: key})
		}
		cancel()
		if err != nil {
			fmt.Printf("  attempt %d: failed, timed out: %v\n", attempt, errors.Is(err, context.DeadlineExceeded))
			continue
		}
		fmt.Printf("  attempt %d: ok, id %s\n", attempt, sent.Id)
	}

	api.mu.Lock()
	defer api.mu.Unlock()
	fmt.Printf("  emails the stand-in sent: %d\n", api.sent)
	fmt.Printf("  Idempotency-Key headers it saw: %q\n", api.keys)
}

func main() {
	run("without a key:", "")
	run("with a key:", "welcome-user/42")
}
