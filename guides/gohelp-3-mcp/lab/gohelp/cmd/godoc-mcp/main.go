// godoc-mcp is an MCP server with one tool, go_doc, over stdio.
//
//	godoc-mcp [-root DIR]
//
// It is meant to be started by an MCP client (gohelp, Claude Code, an editor), which talks to it on
// stdin and stdout. Do not run it in a terminal and type: it answers JSON-RPC, one message per line.
//
// THE RULE: stdout carries the protocol and nothing else. A stray fmt.Println is not JSON, and the client
// drops the connection. So the first thing main does is take stdout away from the rest of the program.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"gohelp/internal/godoc"
	"gohelp/internal/mcp"
)

const version = "v0.1.0"

func main() {
	// The protocol gets the real stdout. Everything else that writes to os.Stdout, a dependency's
	// debugging output or a print left in by mistake, lands on stderr instead, where a client shows it as a log.
	protocol := os.Stdout
	os.Stdout = os.Stderr
	log.SetOutput(os.Stderr)
	log.SetFlags(0)
	log.SetPrefix("godoc-mcp: ")

	root := flag.String("root", ".", "the folder go_doc may look in (its dir argument is relative to this)")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	spec, closeRoot, err := godoc.Tool(*root, godoc.Options{})
	if err != nil {
		log.Fatal(err)
	}
	defer closeRoot()
	srv := mcp.NewServer("godoc", version)
	srv.Logf = func(format string, args ...any) { log.Printf(format, args...) }
	srv.AddTool(spec)

	if err := srv.Serve(ctx, os.Stdin, protocol); err != nil && ctx.Err() == nil {
		fmt.Fprintln(os.Stderr, "godoc-mcp:", err)
		os.Exit(1)
	}
}
