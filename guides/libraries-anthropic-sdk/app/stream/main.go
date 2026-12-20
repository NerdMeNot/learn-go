package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"example.com/claudecalls/standin"
)

func main() {
	// The stand-in streams two pieces of text and then reports "Overloaded",
	// the way the API does when it fails after the answer has started.
	srv := standin.New(func(w http.ResponseWriter, n int) {
		standin.StreamStart(w)
		standin.StreamText(w, "Channels are pipes, ")
		standin.StreamText(w, "and goroutines are ")
		standin.StreamError(w, "overloaded_error", "Overloaded")
	})
	defer srv.Close()

	client := anthropic.NewClient(option.WithBaseURL(srv.URL), option.WithAPIKey("stand-in-key"))
	params := anthropic.MessageNewParams{
		Model:     anthropic.ModelClaudeSonnet5_5,
		MaxTokens: 1024,
		Messages:  []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock("Channels and goroutines?"))},
	}

	fmt.Println("the loop you write first:")
	stream := client.Messages.NewStreaming(context.Background(), params)
	for stream.Next() {
		if delta, ok := stream.Current().AsAny().(anthropic.ContentBlockDeltaEvent); ok {
			if text, ok := delta.Delta.AsAny().(anthropic.TextDelta); ok {
				fmt.Print(text.Text)
			}
		}
	}
	fmt.Println("\ndone, no error")

	fmt.Println()
	fmt.Println("the same loop, then stream.Err():")
	stream = client.Messages.NewStreaming(context.Background(), params)
	for stream.Next() {
		if delta, ok := stream.Current().AsAny().(anthropic.ContentBlockDeltaEvent); ok {
			if text, ok := delta.Delta.AsAny().(anthropic.TextDelta); ok {
				fmt.Print(text.Text)
			}
		}
	}
	fmt.Println()
	if err := stream.Err(); err != nil {
		fmt.Println("error:", err)
	}
}
