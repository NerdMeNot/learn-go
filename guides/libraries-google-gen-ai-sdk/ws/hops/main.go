package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"

	"google.golang.org/genai"
)

// The stand-in answers the first two requests with "I'm not done" (finish reason
// CONTINUATION, plus a token to resume from, which is base64 for "token") and the
// third with the end of the answer.
func ask(cfg *genai.GenerateContentConfig) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		if n < 3 {
			fmt.Fprintf(w, `{"candidates":[{"content":{"role":"model","parts":[{"text":"part %d, "}]},"finishReason":"CONTINUATION","continuationToken":"dG9rZW4="}]}`, n)
			return
		}
		fmt.Fprint(w, `{"candidates":[{"content":{"role":"model","parts":[{"text":"part 3."}]},"finishReason":"STOP"}]}`)
	}))
	defer srv.Close()

	client, err := genai.NewClient(context.Background(), &genai.ClientConfig{
		APIKey: "not-a-real-key", Backend: genai.BackendGeminiAPI,
		HTTPOptions: genai.HTTPOptions{BaseURL: srv.URL},
	})
	if err != nil {
		panic(err)
	}
	res, err := client.Models.GenerateContent(context.Background(), "gemini-3.8-flash", genai.Text("hi"), cfg)
	fmt.Printf("  err: %v\n  text: %q\n  finish reason: %s\n  requests the stand-in saw: %d\n",
		err, res.Text(), res.Candidates[0].FinishReason, hits.Load())
}

func main() {
	fmt.Println("default config:")
	ask(nil)
	fmt.Println("AutomaticContinuation: false:")
	ask(&genai.GenerateContentConfig{AutomaticContinuation: genai.Ptr(false)})
}
