// client: a real MCP client over stdio. It starts the server command it is given,
// lists the tools, and makes one call.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	tool := flag.String("tool", "go_doc", "tool to call")
	argsJSON := flag.String("args", "{}", "the arguments, as JSON")
	timeout := flag.Duration("timeout", 30*time.Second, "give up on the call after this long")
	linger := flag.Duration("linger", 0, "after a failed call, stay connected this long before closing")
	list := flag.Bool("list", false, "print the tools and their schemas, and stop")
	flag.Parse()

	ctx := context.Background()
	client := mcp.NewClient(&mcp.Implementation{Name: "lab-client", Version: "v0.0.1"}, nil)
	cmd := exec.Command(flag.Arg(0), flag.Args()[1:]...)
	cmd.Stderr = os.Stderr // like a real client: the server's log lines go to the person, not into the protocol
	session, err := client.Connect(ctx, &mcp.CommandTransport{Command: cmd}, nil)
	if err != nil {
		log.Fatalf("connect: %v", err)
	}
	defer session.Close()

	if *list {
		tools, err := session.ListTools(ctx, nil)
		if err != nil {
			log.Fatalf("list: %v", err)
		}
		for _, t := range tools.Tools {
			b, _ := json.MarshalIndent(t, "", "  ")
			fmt.Println(string(b))
		}
		return
	}

	var args map[string]any
	if err := json.Unmarshal([]byte(*argsJSON), &args); err != nil {
		log.Fatalf("args: %v", err)
	}
	callCtx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()
	start := time.Now()
	res, err := session.CallTool(callCtx, &mcp.CallToolParams{Name: *tool, Arguments: args})
	if err != nil {
		fmt.Printf("protocol error after %s: %v\n", time.Since(start).Round(100*time.Millisecond), err)
		time.Sleep(*linger) // stay connected a moment: what does the server do now?
		return
	}
	if res.IsError {
		fmt.Println("tool error:")
	}
	for _, c := range res.Content {
		if t, ok := c.(*mcp.TextContent); ok {
			fmt.Println(t.Text)
		}
	}
}
