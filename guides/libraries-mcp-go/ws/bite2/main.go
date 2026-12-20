package main

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	ctx := context.Background()

	s := server.NewMCPServer("kitchen", "0.1.0", server.WithToolCapabilities(false))
	s.AddTool(mcp.NewTool("book_as_result", mcp.WithDescription("Book a table")),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return mcp.NewToolResultError("the restaurant is closed on Mondays"), nil
		})
	s.AddTool(mcp.NewTool("book_as_error", mcp.WithDescription("Book a table")),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return nil, errors.New("the restaurant is closed on Mondays")
		})

	c, err := client.NewInProcessClient(s)
	if err != nil {
		log.Fatal(err)
	}
	defer c.Close()
	if err := c.Start(ctx); err != nil {
		log.Fatal(err)
	}
	hi := mcp.InitializeRequest{}
	hi.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
	hi.Params.ClientInfo = mcp.Implementation{Name: "page-client", Version: "0.1.0"}
	if _, err := c.Initialize(ctx, hi); err != nil {
		log.Fatal(err)
	}

	for _, name := range []string{"book_as_result", "book_as_error"} {
		req := mcp.CallToolRequest{}
		req.Params.Name = name
		res, err := c.CallTool(ctx, req)
		fmt.Printf("%s\n", name)
		fmt.Printf("  Go error:       %v\n", err)
		if res != nil {
			fmt.Printf("  result.IsError: %v\n", res.IsError)
			fmt.Printf("  result text:    %s\n", mcp.GetTextFromContent(res.Content[0]))
		} else {
			fmt.Printf("  result:         nil\n")
		}
	}
}
