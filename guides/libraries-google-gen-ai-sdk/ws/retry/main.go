package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"

	"google.golang.org/genai"
	"google.golang.org/genai/interactions/models/interactions"
	"google.golang.org/genai/interactions/models/operations"
	"google.golang.org/genai/interactions/retry"
)

// The server is a stand-in that answers every request with "429, slow down"
// and counts how many requests it gets. The two APIs spell their error bodies
// a little differently, so it answers each one in its own style.
func standIn(hits *atomic.Int32) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)
		if strings.Contains(r.URL.Path, "/interactions") {
			fmt.Fprint(w, `{"error":{"code":"rate_limited","message":"stand-in says slow down"}}`)
			return
		}
		fmt.Fprint(w, `{"error":{"code":429,"message":"stand-in says slow down","status":"RESOURCE_EXHAUSTED"}}`)
	}))
}

func generateContent(c *genai.Client) error {
	_, err := c.Models.GenerateContent(context.Background(), "gemini-3.8-flash", genai.Text("hi"), nil)
	return err
}

func interaction(c *genai.Client, opts ...operations.Option) error {
	body := operations.NewCreateInteractionRequestBody(interactions.CreateModelInteraction{
		Model: interactions.ModelGemini38Flash,
		Input: genai.Ptr(interactions.NewInteractionsInput("hi")),
	})
	_, err := c.Interactions.Create(context.Background(), operations.CreateInteractionRequest{Body: body}, opts...)
	return err
}

// onceMore is Interactions' own retry setting: one retry, with a short pause.
func onceMore(c *genai.Client) error {
	one := 1
	return interaction(c, operations.WithRetries(retry.Config{
		Strategy:   "attempt-count-backoff",
		Backoff:    &retry.BackoffStrategy{InitialInterval: 10, MaxInterval: 10, Exponent: 1, MaxElapsedTime: 1000},
		MaxRetries: &one,
	}))
}

func try(label string, call func(*genai.Client) error, retry *genai.HTTPRetryOptions) {
	var hits atomic.Int32
	srv := standIn(&hits)
	defer srv.Close()

	client, err := genai.NewClient(context.Background(), &genai.ClientConfig{
		APIKey:      "not-a-real-key",
		Backend:     genai.BackendGeminiAPI,
		HTTPOptions: genai.HTTPOptions{BaseURL: srv.URL, RetryOptions: retry},
	})
	if err != nil {
		panic(err)
	}
	err = call(client)
	fmt.Printf("%-46s requests: %d\n  error: %v\n", label, hits.Load(), err)
}

func main() {
	two, quick := int32(2), 0.01
	twice := &genai.HTTPRetryOptions{Attempts: &two, InitialDelay: &quick}

	try("GenerateContent, no retry options:", generateContent, nil)
	try("GenerateContent, Attempts: 2:", generateContent, twice)
	try("Interactions.Create, Attempts: 2:", func(c *genai.Client) error { return interaction(c) }, twice)
	try("Interactions.Create, WithRetries (1 retry):", onceMore, twice)
}
