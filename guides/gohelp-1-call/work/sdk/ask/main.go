// ask: the blocking call, written with the official SDK.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/anthropics/anthropic-sdk-go/v2"
)

func main() {
	log.SetFlags(0)
	client := anthropic.NewClient() // reads ANTHROPIC_API_KEY and ANTHROPIC_BASE_URL

	message, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
		Model:     anthropic.ModelClaudeSonnet5_5,
		MaxTokens: 1024,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock("In one sentence: what is a goroutine?")),
		},
	})
	var apierr *anthropic.Error
	if errors.As(err, &apierr) {
		log.Fatalf("the API said %d %s: %s", apierr.StatusCode, apierr.Type(), apierr.Message)
	} else if err != nil {
		log.Fatal(err)
	}
	for _, block := range message.Content {
		if text, ok := block.AsAny().(anthropic.TextBlock); ok {
			fmt.Println(text.Text)
		}
	}
	fmt.Printf("stop_reason=%s input_tokens=%d output_tokens=%d\n", message.StopReason, message.Usage.InputTokens, message.Usage.OutputTokens)
}
