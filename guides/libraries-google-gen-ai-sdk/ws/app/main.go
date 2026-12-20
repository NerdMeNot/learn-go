package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"

	"google.golang.org/genai"
	"google.golang.org/genai/interactions/models/interactions"
	"google.golang.org/genai/interactions/models/operations"
)

// The "Gemini API" in this program is a stand-in: an httptest server that prints
// what it receives and answers with a canned reply.
func standIn() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		fmt.Printf("  stand-in got %s %s\n", r.Method, r.URL.Path)
		fmt.Printf("  x-goog-api-key: %s\n", r.Header.Get("X-Goog-Api-Key"))
		fmt.Printf("  body: %s\n", body)
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(r.URL.Path, "/interactions") {
			fmt.Fprint(w, `{"id":"stand-in-1","status":"completed","steps":[{"type":"model_output","content":[{"type":"text","text":"Hello from the stand-in (interactions)."}]}]}`)
			return
		}
		fmt.Fprint(w, `{"candidates":[{"content":{"role":"model","parts":[{"text":"Hello from the stand-in (generateContent)."}]},"finishReason":"STOP"}]}`)
	}))
}

func main() {
	srv := standIn()
	defer srv.Close()

	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:      "not-a-real-key",
		Backend:     genai.BackendGeminiAPI,
		HTTPOptions: genai.HTTPOptions{BaseURL: srv.URL},
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Models.GenerateContent:")
	res, err := client.Models.GenerateContent(ctx, "gemini-3.8-flash", genai.Text("Say hello."), nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("  text:", res.Text())

	fmt.Println("Interactions.Create:")
	body := operations.NewCreateInteractionRequestBody(interactions.CreateModelInteraction{
		Model: interactions.ModelGemini38Flash,
		Input: genai.Ptr(interactions.NewInteractionsInput("Say hello.")),
	})
	ires, err := client.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body})
	if err != nil {
		log.Fatal(err)
	}
	if ires.Interaction != nil && ires.Interaction.OutputText != nil {
		fmt.Println("  text:", *ires.Interaction.OutputText)
	}
}
