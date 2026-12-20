package main

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/schema"
)

func main() {
	ctx := context.Background()

	vars := map[string]any{"topic": "Go"}

	tpl := prompt.FromMessages(schema.FString,
		schema.SystemMessage(`Reply as JSON, like {"answer": "..."}.`),
		schema.UserMessage("Tell me about {topic}."),
	)
	msgs, err := tpl.Format(ctx, vars)
	fmt.Println("f-string:", len(msgs), err)

	// Same prompt, Go's own template syntax: braces are plain text there.
	tpl = prompt.FromMessages(schema.GoTemplate,
		schema.SystemMessage(`Reply as JSON, like {"answer": "..."}.`),
		schema.UserMessage("Tell me about {{.topic}}."),
	)
	msgs, err = tpl.Format(ctx, vars)
	fmt.Println("go template:", len(msgs), err)
	for _, m := range msgs {
		fmt.Printf("  %s: %s\n", m.Role, m.Content)
	}
}
