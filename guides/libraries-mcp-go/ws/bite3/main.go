package main

import (
	"context"
	"fmt"
	"log"

	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/mcp"
)

func main() {
	ctx := context.Background()

	c, err := client.NewStdioMCPClient("./noisy.bin", nil)
	if err != nil {
		log.Fatal(err)
	}
	defer c.Close()

	hi := mcp.InitializeRequest{}
	hi.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
	hi.Params.ClientInfo = mcp.Implementation{Name: "page-client", Version: "0.1.0"}
	if _, err := c.Initialize(ctx, hi); err != nil {
		log.Fatal(err)
	}

	req := mcp.CallToolRequest{}
	req.Params.Name = "ping"
	res, err := c.CallTool(ctx, req)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("mcp-go's own client got:", mcp.GetTextFromContent(res.Content[0]))
}
