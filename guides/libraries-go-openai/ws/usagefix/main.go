package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"

	openai "github.com/sashabaranov/go-openai"

	"example.com/gopenai/standin"
)

func main() {
	log.SetFlags(0)

	srv := standin.New(func(w http.ResponseWriter, r *http.Request, n int) {
		standin.StreamStart(w)
		standin.Chunk(w, "Hello", "")
		standin.Chunk(w, ", world", "stop")
		standin.UsageChunk(w)
		standin.Done(w)
	})
	defer srv.Close()

	config := openai.DefaultConfig("stand-in-key")
	config.BaseURL = srv.URL + "/v1"
	client := openai.NewClientWithConfig(config)

	stream, err := client.CreateChatCompletionStream(context.Background(), openai.ChatCompletionRequest{
		Model: openai.GPT4oMini,
		Messages: []openai.ChatCompletionMessage{
			{Role: openai.ChatMessageRoleUser, Content: "Say hello."},
		},
		StreamOptions: &openai.StreamOptions{IncludeUsage: true},
	})
	if err != nil {
		log.Fatal(err)
	}
	defer stream.Close()

	for {
		chunk, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			log.Fatal(err)
		}
		if len(chunk.Choices) > 0 {
			fmt.Print(chunk.Choices[0].Delta.Content)
		}
		if chunk.Usage != nil {
			fmt.Printf("\n(%d tokens in, %d out)\n", chunk.Usage.PromptTokens, chunk.Usage.CompletionTokens)
		}
	}
}
