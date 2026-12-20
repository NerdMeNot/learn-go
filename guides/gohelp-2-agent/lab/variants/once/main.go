// once is a throwaway program, not part of gohelp: one question, one tool, and exactly one round trip.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"gohelp/internal/claude"
)

var tools = []claude.ToolDef{{
	Name:        "read_file",
	Description: "Read a file in the project.",
	InputSchema: json.RawMessage(`{"type":"object","properties":{"path":{"type":"string"}},"required":["path"]}`),
}}

func main() {
	c, err := claude.NewFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	ctx := context.Background()
	messages := []claude.Message{claude.User(os.Args[1])}

	resp, err := c.Complete(ctx, claude.Request{Messages: messages, Tools: tools})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("model:", resp.Text())

	var results []claude.Block
	for _, use := range resp.ToolUses() {
		var in struct{ Path string }
		json.Unmarshal(use.Input, &in)
		fmt.Println("> read_file", in.Path)
		data, err := os.ReadFile(in.Path)
		if err != nil {
			results = append(results, claude.ToolResult(use.ID, err.Error(), true))
			continue
		}
		results = append(results, claude.ToolResult(use.ID, string(data), false))
	}

	// the second request: what it said, then what we found
	messages = append(messages, resp.Message(), claude.UserBlocks(results...))
	resp, err = c.Complete(ctx, claude.Request{Messages: messages, Tools: tools})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("model:", resp.Text())
	for _, use := range resp.ToolUses() {
		fmt.Printf("it also wants: %s %s\n", use.Name, use.Input)
	}
	fmt.Println("stop_reason:", resp.StopReason)
}
