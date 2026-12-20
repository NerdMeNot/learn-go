package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"

	openai "github.com/sashabaranov/go-openai"

	"example.com/gopenai/standin"
)

func main() {
	log.SetFlags(0)

	// The first request is told to slow down. The second is fine.
	srv := standin.New(func(w http.ResponseWriter, r *http.Request, n int) {
		if n == 1 {
			standin.Error(w, http.StatusTooManyRequests, "rate_limit_exceeded", "Rate limit reached. Try again in 1s.", "Retry-After", "1")
			return
		}
		standin.Chat(w, "Here you go.")
	})
	defer srv.Close()

	config := openai.DefaultConfig("stand-in-key")
	config.BaseURL = srv.URL + "/v1"
	client := openai.NewClientWithConfig(config)

	req := openai.ChatCompletionRequest{
		Model: openai.GPT4oMini,
		Messages: []openai.ChatCompletionMessage{
			{Role: openai.ChatMessageRoleUser, Content: "Hello!"},
		},
	}

	_, err := client.CreateChatCompletion(context.Background(), req)
	fmt.Println("error:   ", err)
	fmt.Println("requests:", len(srv.Seen()))

	var apiErr *openai.APIError
	if errors.As(err, &apiErr) {
		fmt.Println("status:  ", apiErr.HTTPStatusCode, "type:", apiErr.Type)
	}

	// Trying again is your job. This is the whole loop, with no waiting.
	resp, err := client.CreateChatCompletion(context.Background(), req)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("retry:   ", resp.Choices[0].Message.Content)
	fmt.Println("requests:", len(srv.Seen()))
}
