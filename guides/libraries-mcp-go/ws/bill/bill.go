// Package bill is the little MCP server every program on the page talks to:
// one tool that splits a restaurant bill.
package bill

import (
	"context"
	"fmt"
	"math"

	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// NewServer builds the server. Extra options go on the end.
func NewServer(opts ...server.ServerOption) *server.MCPServer {
	opts = append([]server.ServerOption{server.WithToolCapabilities(false)}, opts...)
	s := server.NewMCPServer("bill-splitter", "0.1.0", opts...)

	tool := mcp.NewTool("split_bill",
		mcp.WithDescription("Split a restaurant bill between friends"),
		mcp.WithNumber("total", mcp.Required(), mcp.Description("Bill total, in pounds")),
		mcp.WithInteger("people", mcp.Required(), mcp.Min(1), mcp.Description("How many people are paying")),
		mcp.WithString("rounding", mcp.Enum("exact", "up"), mcp.Description("Round each share up to a whole pound")),
	)
	s.AddTool(tool, splitBill)
	return s
}

func splitBill(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	total, err := req.RequireFloat("total")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	people, err := req.RequireInt("people")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	each := total / float64(people)
	if req.GetString("rounding", "exact") == "up" {
		each = math.Ceil(each)
	}
	return mcp.NewToolResultText(fmt.Sprintf("£%.2f each", each)), nil
}

// Connect starts an in-process client for s and runs the MCP handshake.
func Connect(ctx context.Context, s *server.MCPServer) (*client.Client, *mcp.InitializeResult, error) {
	c, err := client.NewInProcessClient(s)
	if err != nil {
		return nil, nil, err
	}
	if err := c.Start(ctx); err != nil {
		return nil, nil, err
	}
	hi := mcp.InitializeRequest{}
	hi.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
	hi.Params.ClientInfo = mcp.Implementation{Name: "page-client", Version: "0.1.0"}
	res, err := c.Initialize(ctx, hi)
	if err != nil {
		return nil, nil, err
	}
	return c, res, nil
}

// SplitBill calls the tool and describes what came back in one line.
func SplitBill(ctx context.Context, c *client.Client, args map[string]any) string {
	req := mcp.CallToolRequest{}
	req.Params.Name = "split_bill"
	req.Params.Arguments = args
	res, err := c.CallTool(ctx, req)
	if err != nil {
		return "Go error: " + err.Error()
	}
	text := mcp.GetTextFromContent(res.Content[0])
	if res.IsError {
		return "isError result: " + text
	}
	return text
}
