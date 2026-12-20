package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"gohelp/internal/agent"
	"gohelp/internal/mcp"
)

// serverList is the repeatable --mcp flag: each value is a command line, split on spaces.
type serverList []string

func (s *serverList) String() string     { return strings.Join(*s, "; ") }
func (s *serverList) Set(v string) error { *s = append(*s, v); return nil }

// startServers starts each MCP server and returns their tools as agent tools, and a function that stops them.
func startServers(ctx context.Context, cmds []string, callTimeout time.Duration, logw io.Writer) ([]agent.Tool, func(), error) {
	var all []agent.Tool
	var clients []*mcp.Client
	stop := func() {
		for _, c := range clients {
			c.Close()
		}
	}
	for _, line := range cmds {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		hctx, cancel := context.WithTimeout(ctx, 15*time.Second)
		c, err := mcp.Start(hctx, mcp.Command{Path: f[0], Args: f[1:], Log: logw})
		if err != nil {
			cancel()
			stop()
			return nil, nil, err
		}
		clients = append(clients, c)
		ts, err := c.AgentTools(hctx, callTimeout)
		cancel()
		if err != nil {
			stop()
			return nil, nil, err
		}
		all = append(all, ts...)
	}
	return all, stop, nil
}

// mcpCmd is `gohelp mcp tools -- SERVER [ARGS...]`: what a client sees when it asks a server for its tools.
func mcpCmd(ctx context.Context, args []string, e env) int {
	if len(args) == 0 || args[0] != "tools" {
		fmt.Fprintln(e.err, "usage: gohelp mcp tools -- SERVER [ARGS...]")
		return 2
	}
	rest := args[1:]
	if len(rest) > 0 && rest[0] == "--" {
		rest = rest[1:]
	}
	if len(rest) == 0 {
		fmt.Fprintln(e.err, "usage: gohelp mcp tools -- SERVER [ARGS...]")
		return 2
	}
	hctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	c, err := mcp.Start(hctx, mcp.Command{Path: rest[0], Args: rest[1:], Log: &lockedWriter{w: e.err}})
	if err != nil {
		fmt.Fprintln(e.err, "gohelp:", err)
		return 1
	}
	defer c.Close()
	tools, err := c.ListTools(hctx)
	if err != nil {
		fmt.Fprintln(e.err, "gohelp:", err)
		return 1
	}
	fmt.Fprintf(e.out, "server %s %s, protocol %s, %d tool(s)\n", c.Info.Name, c.Info.Version, c.ProtocolVersion, len(tools))
	enc := json.NewEncoder(e.out)
	enc.SetIndent("", "  ")
	for _, t := range tools {
		fmt.Fprintln(e.out)
		enc.Encode(t)
	}
	return 0
}

// lockedWriter lets the goroutine that copies a server's stderr and the main goroutine share one writer.
type lockedWriter struct {
	mu sync.Mutex
	w  io.Writer
}

func (l *lockedWriter) Write(b []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.w.Write(b)
}
