package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type ShoutArgs struct {
	Text string `json:"text" jsonschema:"the text to shout"`
}

type ShoutResult struct {
	Shouted string `json:"shouted"`
}

func shout(ctx context.Context, req *mcp.CallToolRequest, in ShoutArgs) (*mcp.CallToolResult, ShoutResult, error) {
	return nil, ShoutResult{Shouted: strings.ToUpper(in.Text) + "!"}, nil
}

func main() {
	ctx := context.Background()

	server := mcp.NewServer(&mcp.Implementation{Name: "shouter", Version: "v0.1.0"}, nil)
	mcp.AddTool(server, &mcp.Tool{Name: "shout", Description: "Shout some text"}, shout)

	// The MCP endpoint is an http.Handler, so it sits in a mux next to anything else.
	mux := http.NewServeMux()
	mux.Handle("/mcp", mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server { return server }, nil))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) { fmt.Fprintln(w, "ok") })

	// httptest stands in for a real listener: it is a real HTTP server on a local port.
	ts := httptest.NewServer(mux)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/healthz")
	if err != nil {
		log.Fatal(err)
	}
	resp.Body.Close()
	fmt.Println("GET /healthz:", resp.Status)

	client := mcp.NewClient(&mcp.Implementation{Name: "tester", Version: "v0.1.0"}, nil)
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: ts.URL + "/mcp"}, nil)
	if err != nil {
		log.Fatal(err)
	}
	defer session.Close()

	res, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "shout",
		Arguments: map[string]any{"text": "hello over http"},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("POST /mcp:", res.Content[0].(*mcp.TextContent).Text)
}
