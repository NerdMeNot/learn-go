package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"example.com/mcpgo/bill"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	ctx := context.Background()
	c, info, err := bill.Connect(ctx, bill.NewServer(server.WithRecovery()))
	if err != nil {
		log.Fatal(err)
	}
	defer c.Close()

	fmt.Printf("server: %s %s\n", info.ServerInfo.Name, info.ServerInfo.Version)
	fmt.Printf("agreed protocol version: %s (newest this library knows: %s)\n\n",
		info.ProtocolVersion, mcp.LATEST_PROTOCOL_VERSION)

	tools, err := c.ListTools(ctx, mcp.ListToolsRequest{})
	if err != nil {
		log.Fatal(err)
	}
	for _, t := range tools.Tools {
		out, _ := json.MarshalIndent(t, "", "  ")
		fmt.Println("tools/list says:")
		fmt.Println(string(out))
	}

	fmt.Println()
	fmt.Println(bill.SplitBill(ctx, c, map[string]any{"total": 84.5, "people": 3}))
	fmt.Println(bill.SplitBill(ctx, c, map[string]any{"total": 84.5, "people": 3, "rounding": "up"}))
}
