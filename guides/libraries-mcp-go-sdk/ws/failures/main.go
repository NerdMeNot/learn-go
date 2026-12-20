package main

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Args struct {
	Text string `json:"text"`
}

type Result struct {
	Length int `json:"length"`
}

func measure(ctx context.Context, req *mcp.CallToolRequest, in Args) (*mcp.CallToolResult, Result, error) {
	if in.Text == "" {
		return nil, Result{}, errors.New("nothing to measure")
	}
	return nil, Result{Length: len(in.Text)}, nil
}

func main() {
	ctx := context.Background()

	server := mcp.NewServer(&mcp.Implementation{Name: "measure", Version: "v0.1.0"}, nil)
	mcp.AddTool(server, &mcp.Tool{Name: "measure", Description: "Length of some text"}, measure)

	serverSide, clientSide := mcp.NewInMemoryTransports()
	serverSession, err := server.Connect(ctx, serverSide, nil)
	if err != nil {
		log.Fatal(err)
	}
	defer serverSession.Close()
	client := mcp.NewClient(&mcp.Implementation{Name: "tester", Version: "v0.1.0"}, nil)
	session, err := client.Connect(ctx, clientSide, nil)
	if err != nil {
		log.Fatal(err)
	}
	defer session.Close()

	calls := []struct {
		label string
		name  string
		args  any
	}{
		{"works", "measure", map[string]any{"text": "hello"}},
		{"handler returns an error", "measure", map[string]any{"text": ""}},
		{"argument missing", "measure", map[string]any{}},
		{"argument has the wrong type", "measure", map[string]any{"text": 42}},
		{"no such tool", "nope", map[string]any{}},
	}
	for _, c := range calls {
		res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: c.name, Arguments: c.args})
		fmt.Printf("%s\n  err:     %v\n", c.label, err)
		if res != nil {
			text := res.Content[0].(*mcp.TextContent).Text
			fmt.Printf("  IsError: %v\n  text:    %s\n", res.IsError, text)
		}
	}
}
