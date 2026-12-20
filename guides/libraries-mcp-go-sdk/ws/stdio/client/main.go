package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	log.SetFlags(0)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// Start the server as a child process and talk to it over its stdin and stdout.
	cmd := exec.Command("go", "run", os.Args[1])
	cmd.Stderr = os.Stderr

	client := mcp.NewClient(&mcp.Implementation{Name: "tester", Version: "v0.1.0"}, nil)
	session, err := client.Connect(ctx, &mcp.CommandTransport{Command: cmd}, nil)
	if err != nil {
		log.Fatalf("connect: %v", err)
	}
	defer session.Close()

	res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "ping"})
	if err != nil {
		log.Fatalf("call: %v", err)
	}
	fmt.Println("reply:", res.Content[0].(*mcp.TextContent).Text)
}
