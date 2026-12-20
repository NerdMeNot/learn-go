package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	"google.golang.org/genai"
)

// Two replies a stand-in server gives. Both are successful HTTP responses.
var replies = map[string]string{
	"prompt blocked": `{"promptFeedback":{"blockReason":"SAFETY"}}`,
	"cut short":      `{"candidates":[{"content":{"role":"model","parts":[{"text":"The three largest cities in Spain are Madrid, Barcelona and"}]},"finishReason":"MAX_TOKENS"}]}`,
}

func main() {
	for _, name := range []string{"prompt blocked", "cut short"} {
		reply := replies[name]
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, reply)
		}))

		client, err := genai.NewClient(context.Background(), &genai.ClientConfig{
			APIKey:      "not-a-real-key",
			Backend:     genai.BackendGeminiAPI,
			HTTPOptions: genai.HTTPOptions{BaseURL: srv.URL},
		})
		if err != nil {
			panic(err)
		}
		res, err := client.Models.GenerateContent(context.Background(), "gemini-3.8-flash", genai.Text("hi"), nil)
		fmt.Printf("%s:\n  err: %v\n  text: %q\n", name, err, res.Text())
		if res.PromptFeedback != nil {
			fmt.Println("  PromptFeedback.BlockReason:", res.PromptFeedback.BlockReason)
		}
		if len(res.Candidates) > 0 {
			fmt.Println("  Candidates[0].FinishReason:", res.Candidates[0].FinishReason)
		}
		srv.Close()
	}
}
