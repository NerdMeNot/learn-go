package main

import (
	"context"
	"fmt"
	"log"

	"example.com/mcpgo/bill"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	ctx := context.Background()

	calls := []struct {
		what string
		args map[string]any
	}{
		{"people is 0 (the schema says minimum 1)", map[string]any{"total": 90, "people": 0}},
		{"people is 2.9 (the schema says integer)", map[string]any{"total": 90, "people": 2.9}},
		{"rounding is \"down\" (the schema allows exact or up)", map[string]any{"total": 90, "people": 3, "rounding": "down"}},
	}

	servers := []struct {
		name string
		srv  *server.MCPServer
	}{
		{"default server", bill.NewServer()},
		{"with WithInputSchemaValidation()", bill.NewServer(server.WithInputSchemaValidation())},
	}

	for _, s := range servers {
		c, _, err := bill.Connect(ctx, s.srv)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("==", s.name)
		for _, call := range calls {
			fmt.Printf("%s\n  -> %s\n", call.what, bill.SplitBill(ctx, c, call.args))
		}
		fmt.Println()
		c.Close()
	}
}
