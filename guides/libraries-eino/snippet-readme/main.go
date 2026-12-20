package main

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/schema"

	"example.com/eino/fake"
)

func main() {
	ctx := context.Background()

	// The README builds its chat model with openai.NewChatModel. This is the
	// stand-in model instead; everything below it is the README's loop.
	chatModel := &fake.Model{Script: func(history []*schema.Message, tools []*schema.ToolInfo) *schema.Message {
		return schema.AssistantMessage("I'm a stand-in model.", nil)
	}}

	agent, _ := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Model: chatModel,
	})

	runner := adk.NewRunner(ctx, adk.RunnerConfig{Agent: agent})
	iter := runner.Query(ctx, "Hello, who are you?")
	for {
		event, ok := iter.Next()
		if !ok {
			break
		}
		fmt.Println(event.Message.Content)
	}
}
