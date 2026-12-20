package main

import (
	"context"
	"fmt"
	"log"
	"math"
	"net/http"

	openai "github.com/sashabaranov/go-openai"

	"example.com/gopenai/standin"
)

func main() {
	log.SetFlags(0)

	srv := standin.New(func(w http.ResponseWriter, r *http.Request, n int) {
		if r.URL.Path == "/v1/responses" {
			standin.Responses(w, "ok")
			return
		}
		standin.Chat(w, "ok")
	})
	defer srv.Close()

	config := openai.DefaultConfig("stand-in-key")
	config.BaseURL = srv.URL + "/v1"
	client := openai.NewClientWithConfig(config)
	ctx := context.Background()
	ask := []openai.ChatCompletionMessage{{Role: openai.ChatMessageRoleUser, Content: "Pick a number."}}

	// 1. Temperature 0: the most predictable answer you can ask for.
	_, err := client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model: openai.GPT4oMini, Messages: ask, Temperature: 0,
	})
	if err != nil {
		log.Fatal(err)
	}

	// 2. Temperature 0.2, for comparison.
	_, err = client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model: openai.GPT4oMini, Messages: ask, Temperature: 0.2,
	})
	if err != nil {
		log.Fatal(err)
	}

	// 3. The smallest number a float32 can hold that isn't zero.
	_, err = client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model: openai.GPT4oMini, Messages: ask, Temperature: math.SmallestNonzeroFloat32,
	})
	if err != nil {
		log.Fatal(err)
	}

	// 4. The same zero on the Responses API, where Temperature is a *float32.
	zero := float32(0)
	_, err = client.CreateResponse(ctx, openai.CreateResponseRequest{
		Model: openai.GPT4oMini, Input: "Pick a number.", Temperature: &zero,
	})
	if err != nil {
		log.Fatal(err)
	}

	for i, req := range srv.Seen() {
		fmt.Printf("request %d: POST %s\n%s\n\n", i+1, req.Path, req.Body)
	}
}
