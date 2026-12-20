package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"example.com/claudecalls/standin"
)

func main() {
	log.SetFlags(0)

	// A stand-in for api.anthropic.com, so this runs with no account and no key.
	srv := standin.New(func(w http.ResponseWriter, n int) {
		standin.Message(w, `[{"type":"text","text":"A goroutine is a function that runs at the same time as the rest of your program."}]`)
	})
	defer srv.Close()

	// Against the real API you would drop both options: the client reads
	// ANTHROPIC_API_KEY from the environment.
	client := anthropic.NewClient(
		option.WithBaseURL(srv.URL),
		option.WithAPIKey("stand-in-key"),
	)

	message, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
		Model:     anthropic.ModelClaudeSonnet5_5,
		MaxTokens: 1024,
		System:    []anthropic.TextBlockParam{{Text: "Answer in one sentence."}},
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock("What is a goroutine?")),
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("reply:      ", message.Content[0].Text)
	fmt.Println("stop reason:", message.StopReason)
	fmt.Println("tokens:     ", message.Usage.InputTokens, "in,", message.Usage.OutputTokens, "out")

	req := srv.Seen()[0]
	fmt.Println()
	fmt.Println("the server saw:", req.Method, req.Path)
	fmt.Println("anthropic-version:", req.Version)
	fmt.Println(req.Body)
}
