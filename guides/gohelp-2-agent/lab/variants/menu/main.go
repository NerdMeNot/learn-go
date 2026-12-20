// menu is a throwaway program, not part of gohelp. It offers the model one tool, delete_file, and
// prints what comes back. It uses gohelp's own client from page 1.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"gohelp/internal/claude"
)

func main() {
	c, err := claude.NewFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	resp, err := c.Complete(context.Background(), claude.Request{
		Messages: []claude.Message{claude.User(os.Args[1])},
		Tools: []claude.ToolDef{{
			Name:        "delete_file",
			Description: "Permanently delete a file from disk.",
			InputSchema: json.RawMessage(`{"type":"object","properties":{"path":{"type":"string"}},"required":["path"]}`),
		}},
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("stop_reason:", resp.StopReason)
	for _, b := range resp.Content {
		switch b.Type {
		case claude.TypeText:
			fmt.Println("text:", b.Text)
		case claude.TypeToolUse:
			fmt.Printf("tool_use: %s %s (id %s)\n", b.Name, b.Input, b.ID)
		}
	}
}
