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

	// Request 1 is a whole answer. Request 2 stops after two words but ends the response properly,
	// as a proxy might. Request 3 drops the connection.
	srv := standin.New(func(w http.ResponseWriter, r *http.Request, n int) {
		standin.StreamStart(w)
		standin.Chunk(w, "The capital of", "")
		switch n {
		case 1:
			standin.Chunk(w, " France is Paris.", "stop")
			standin.Done(w)
		case 3:
			standin.Abort(w)
		}
	})
	defer srv.Close()

	config := openai.DefaultConfig("stand-in-key")
	config.BaseURL = srv.URL + "/v1"
	client := openai.NewClientWithConfig(config)

	for i := 1; i <= 3; i++ {
		stream, err := client.CreateChatCompletionStream(context.Background(), openai.ChatCompletionRequest{
			Model: openai.GPT4oMini,
			Messages: []openai.ChatCompletionMessage{
				{Role: openai.ChatMessageRoleUser, Content: "What is the capital of France?"},
			},
		})
		if err != nil {
			log.Fatal(err)
		}

		fmt.Printf("answer %d: ", i)
		var finish openai.FinishReason
		for {
			chunk, err := stream.Recv()
			if err != nil {
				fmt.Printf("\n  Recv returned: %v\n", err)
				break
			}
			fmt.Print(chunk.Choices[0].Delta.Content)
			if chunk.Choices[0].FinishReason != "" {
				finish = chunk.Choices[0].FinishReason
			}
		}
		fmt.Printf("  finish reason: %q\n", finish)
		stream.Close()
	}
}
