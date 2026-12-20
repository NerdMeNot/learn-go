package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type PingArgs struct{}

type PingResult struct {
	Reply string `json:"reply"`
}

func ping(ctx context.Context, req *mcp.CallToolRequest, in PingArgs) (*mcp.CallToolResult, PingResult, error) {
	return nil, PingResult{Reply: "pong"}, nil
}

func main() {
	fmt.Fprintln(os.Stderr, "starting ping server...")

	server := mcp.NewServer(&mcp.Implementation{Name: "ping", Version: "v0.1.0"}, nil)
	mcp.AddTool(server, &mcp.Tool{Name: "ping", Description: "Reply with pong"}, ping)
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
