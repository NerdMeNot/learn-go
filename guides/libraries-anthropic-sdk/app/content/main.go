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

	// The stand-in answers the way the API does when the model decides to call a tool.
	srv := standin.New(func(w http.ResponseWriter, n int) {
		standin.Message(w, `[
			{"type":"text","text":"Let me look that up."},
			{"type":"tool_use","id":"toolu_1","name":"get_weather","input":{"city":"Lisbon"}}
		]`)
	})
	defer srv.Close()

	client := anthropic.NewClient(option.WithBaseURL(srv.URL), option.WithAPIKey("stand-in-key"))
	message, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
		Model:     anthropic.ModelClaudeSonnet5_5,
		MaxTokens: 1024,
		Messages:  []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock("Weather in Lisbon?"))},
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("stop reason:", message.StopReason)
	fmt.Printf("Content[0].Text: %q\n", message.Content[0].Text)
	fmt.Printf("Content[1].Text: %q\n", message.Content[1].Text)
	fmt.Println()

	for i, block := range message.Content {
		switch b := block.AsAny().(type) {
		case anthropic.TextBlock:
			fmt.Printf("block %d is text: %q\n", i, b.Text)
		case anthropic.ToolUseBlock:
			fmt.Printf("block %d is a call to %s with %s\n", i, b.Name, b.Input)
		}
	}
}
