package main

import (
	"context"
	"fmt"

	"google.golang.org/genai"
)

func main() {
	// Say you had Vertex AI settings in your config, and you switch the
	// backend to the Gemini API with a key. The key here is a made-up string.
	_, err := genai.NewClient(context.Background(), &genai.ClientConfig{
		APIKey:   "AIza-not-a-real-key",
		Backend:  genai.BackendGeminiAPI,
		Project:  "my-project",
		Location: "us-central1",
	})
	fmt.Println("error:", err)
}
