package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Args struct{}

type Result struct {
	OK bool `json:"ok"`
}

func noop(ctx context.Context, req *mcp.CallToolRequest, in Args) (*mcp.CallToolResult, Result, error) {
	return nil, Result{OK: true}, nil
}

func listTools(label string, opts *mcp.ServerOptions) {
	ctx := context.Background()
	server := mcp.NewServer(&mcp.Implementation{Name: "names", Version: "v0.1.0"}, opts)
	mcp.AddTool(server, &mcp.Tool{Name: "get weather", Description: "A tool with a space in its name"}, noop)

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
	for _, t := range tools.Tools {
		fmt.Printf("%s: client sees the tool %q\n", label, t.Name)
	}
}

func main() {
	fmt.Println("--- default options")
	listTools("default", nil)

	fmt.Println("--- with a logger")
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.Attr{}
			}
			return a
		},
	}))
	listTools("with logger", &mcp.ServerOptions{Logger: logger})
}
