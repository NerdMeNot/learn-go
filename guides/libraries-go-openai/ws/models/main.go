package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	openai "github.com/sashabaranov/go-openai"

	"example.com/gopenai/standin"
)

func main() {
	log.SetFlags(0)

	srv := standin.New(func(w http.ResponseWriter, r *http.Request, n int) {
		standin.Chat(w, "ok")
	})
	defer srv.Close()

	config := openai.DefaultConfig("stand-in-key")
	config.BaseURL = srv.URL + "/v1"
	client := openai.NewClientWithConfig(config)

	ask := []openai.ChatCompletionMessage{{Role: openai.ChatMessageRoleUser, Content: "Pick a number."}}

	// A model name the library knows, with a setting it knows that model refuses.
	_, err := client.CreateChatCompletion(context.Background(), openai.ChatCompletionRequest{
		Model: openai.GPT6Dot2Sol, Messages: ask, Temperature: 0.2,
	})
	fmt.Println("gpt-6.2-sol:       ", err)
	fmt.Println("requests the server got:", len(srv.Seen()))

	// A model name it has never heard of (a local server's, say), with the same setting.
	_, err = client.CreateChatCompletion(context.Background(), openai.ChatCompletionRequest{
		Model: "my-local-model", Messages: ask, Temperature: 0.2,
	})
	fmt.Println("my-local-model:    ", err)
	fmt.Println("requests the server got:", len(srv.Seen()))
}
