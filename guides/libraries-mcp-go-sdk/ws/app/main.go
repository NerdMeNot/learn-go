package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type CountArgs struct {
	Text   string `json:"text" jsonschema:"the text to count words in"`
	Unique bool   `json:"unique,omitempty" jsonschema:"count each different word once"`
}

type CountResult struct {
	Words int `json:"words"`
}

func countWords(ctx context.Context, req *mcp.CallToolRequest, in CountArgs) (*mcp.CallToolResult, CountResult, error) {
	words := strings.Fields(strings.ToLower(in.Text))
	if in.Unique {
		seen := map[string]bool{}
		for _, w := range words {
			seen[w] = true
		}
		return nil, CountResult{Words: len(seen)}, nil
	}
	return nil, CountResult{Words: len(words)}, nil
}

func main() {
	ctx := context.Background()

	// The server: one tool, described by the two structs above.
	server := mcp.NewServer(&mcp.Implementation{Name: "wordy", Version: "v0.1.0"}, nil)
	mcp.AddTool(server, &mcp.Tool{Name: "count_words", Description: "Count the words in some text"}, countWords)

	// Wire a server and a client together in memory, so no process or port is needed.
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

	// What a client (and so a model) is told about the tool.
	tools, err := session.ListTools(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}
	for _, t := range tools.Tools {
		schema, _ := json.MarshalIndent(t.InputSchema, "", "  ")
		fmt.Printf("tool %s: %s\ninput schema:\n%s\n\n", t.Name, t.Description, schema)
	}

	// Calling it.
	res, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "count_words",
		Arguments: map[string]any{"text": "the cat and the other cat", "unique": true},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("isError:", res.IsError)
	fmt.Println("text:", res.Content[0].(*mcp.TextContent).Text)
	structured, _ := json.Marshal(res.StructuredContent)
	fmt.Println("structured:", string(structured))
}
