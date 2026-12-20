package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	openai "github.com/sashabaranov/go-openai"

	"example.com/gopenai/standin"
)

func main() {
	log.SetFlags(0)

	// A stand-in for api.openai.com, so this runs with no account and no key.
	srv := standin.New(func(w http.ResponseWriter, r *http.Request, n int) {
		answer := "A goroutine is a function that runs at the same time as the rest of your program."
		if strings.HasSuffix(r.URL.Path, "/chat/completions") {
			standin.Chat(w, answer)
			return
		}
		standin.Responses(w, answer)
	})
	defer srv.Close()

	// Against the real API you would write openai.NewClient(os.Getenv("OPENAI_API_KEY")).
	// BaseURL is also how you point the client at any server that speaks the same API.
	config := openai.DefaultConfig("stand-in-key")
	config.BaseURL = srv.URL + "/v1"
	client := openai.NewClientWithConfig(config)

	// The client has no timeout of its own, so give every call a deadline.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	response, err := client.CreateResponse(ctx, openai.CreateResponseRequest{
		Model:        openai.GPT6Dot2Sol,
		Instructions: "Answer in one sentence.",
		Input:        "What is a goroutine?",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Responses API:")
	fmt.Println("  reply: ", response.GetOutputText())
	fmt.Println("  tokens:", response.Usage.InputTokens, "in,", response.Usage.OutputTokens, "out")

	chat, err := client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model: openai.GPT4oMini,
		Messages: []openai.ChatCompletionMessage{
			{Role: openai.ChatMessageRoleSystem, Content: "Answer in one sentence."},
			{Role: openai.ChatMessageRoleUser, Content: "What is a goroutine?"},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Chat Completions API:")
	fmt.Println("  reply: ", chat.Choices[0].Message.Content)
	fmt.Println("  tokens:", chat.Usage.PromptTokens, "in,", chat.Usage.CompletionTokens, "out")

	for _, req := range srv.Seen() {
		fmt.Println()
		fmt.Println("the server saw:", req.Method, req.Path)
		fmt.Println("authorization: ", req.Auth)
		fmt.Println(req.Body)
	}
}
