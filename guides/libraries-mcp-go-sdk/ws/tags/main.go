package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Habits from other schema libraries: "required" as a flag, and description=...
type Quiet struct {
	Text string `json:"text" jsonschema:"required"`
	Max  int    `json:"max,omitempty" jsonschema:"the most words to count"`
}

type Loud struct {
	Text string `json:"text" jsonschema:"required,description=the text to count words in"`
}

type Result struct {
	Words int `json:"words"`
}

func quiet(ctx context.Context, req *mcp.CallToolRequest, in Quiet) (*mcp.CallToolResult, Result, error) {
	return nil, Result{}, nil
}

func loud(ctx context.Context, req *mcp.CallToolRequest, in Loud) (*mcp.CallToolResult, Result, error) {
	return nil, Result{}, nil
}

func main() {
	ctx := context.Background()
	server := mcp.NewServer(&mcp.Implementation{Name: "tags", Version: "v0.1.0"}, nil)

	// The first tool is accepted. What did the tag turn into?
	mcp.AddTool(server, &mcp.Tool{Name: "quiet", Description: "tag without a description"}, quiet)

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

	tools, err := session.ListTools(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}
	schema, _ := json.MarshalIndent(tools.Tools[0].InputSchema, "", "  ")
	fmt.Println(string(schema))

	// The second tool is not accepted.
	defer func() {
		fmt.Println("AddTool panicked:", recover())
	}()
	mcp.AddTool(server, &mcp.Tool{Name: "loud", Description: "tag in another style"}, loud)
	fmt.Println("not reached")
}
