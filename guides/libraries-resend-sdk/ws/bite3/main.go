package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"

	"github.com/resend/resend-go/v4"
)

type reply struct {
	status  int
	name    string
	message string
	headers map[string]string
}

// The stand-in answers with whichever reply the email's subject asks for.
var replies = map[string]reply{
	"bad address": {422, "validation_error", "stand-in: the to field is not a valid address", nil},
	"too fast": {429, "rate_limit_exceeded", "stand-in: too many requests", map[string]string{
		"ratelimit-limit": "10", "ratelimit-remaining": "0", "ratelimit-reset": "1", "retry-after": "1",
	}},
	"out of quota": {429, "daily_quota_exceeded", "stand-in: the daily quota is used up", nil},
}

func handler(w http.ResponseWriter, r *http.Request) {
	var req resend.SendEmailRequest
	json.NewDecoder(r.Body).Decode(&req)
	rep := replies[req.Subject]
	for k, v := range rep.headers {
		w.Header().Set(k, v)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(rep.status)
	json.NewEncoder(w).Encode(map[string]any{
		"statusCode": rep.status, "name": rep.name, "message": rep.message,
	})
}

// naive retries anything that is a rate limit error.
func naive(err error) bool {
	return errors.Is(err, resend.ErrRateLimit)
}

// careful retries only the per-second limit; a used-up quota will not
// clear by waiting a second.
func careful(err error) bool {
	var rl *resend.RateLimitError
	return errors.As(err, &rl) && rl.Name == "rate_limit_exceeded"
}

func main() {
	srv := httptest.NewServer(http.HandlerFunc(handler))
	defer srv.Close()

	client := resend.NewClient("re_stand_in_key")
	client.BaseURL, _ = url.Parse(srv.URL + "/")

	for _, subject := range []string{"bad address", "too fast", "out of quota"} {
		_, err := client.Emails.Send(&resend.SendEmailRequest{
			From:    "Acme <hello@acme.example>",
			To:      []string{"ada@example.com"},
			Subject: subject,
			Text:    "hi",
		})
		fmt.Printf("== %s\n", subject)
		fmt.Println("  Println(err):", err)

		var apiErr *resend.ResendError
		var rlErr *resend.RateLimitError
		switch {
		case errors.As(err, &apiErr):
			fmt.Printf("  ResendError: status %d, name %s\n", apiErr.StatusCode, apiErr.Name)
		case errors.As(err, &rlErr):
			fmt.Printf("  RateLimitError: name %s, retry-after %q\n", rlErr.Name, rlErr.RetryAfter)
		}
		fmt.Printf("  retry if Is(ErrRateLimit): %v, retry if name is rate_limit_exceeded: %v\n", naive(err), careful(err))
	}
}
