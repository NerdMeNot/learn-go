package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"gohelp/internal/agent"
)

// AgentTools turns the server's tools into agent tools, so the loop treats them like its own.
//
// The model sees them as mcp__SERVER__TOOL (the convention Claude Code uses too), which says where a tool
// came from and keeps two servers' tools apart. A tool whose annotations say readOnlyHint: true runs without
// asking; any other tool is confirmed like edit_file and run are, because what a server says about its own
// tools is a hint, and the person who started the server is the one who decides what it may do.
//
// callTimeout bounds one call (0: a minute). Whatever the server returns is text written by someone else:
// it goes into the conversation as a tool result, and the model reads it as it reads anything.
func (c *Client) AgentTools(ctx context.Context, callTimeout time.Duration) ([]agent.Tool, error) {
	tools, err := c.ListTools(ctx)
	if err != nil {
		return nil, err
	}
	if callTimeout <= 0 {
		callTimeout = time.Minute
	}
	var out []agent.Tool
	for _, t := range tools {
		rt := remoteTool{c: c, t: t, name: safeName("mcp__" + c.Info.Name + "__" + t.Name), timeout: callTimeout}
		if t.ReadOnly() {
			out = append(out, rt)
		} else {
			out = append(out, confirmedTool{rt})
		}
	}
	return out, nil
}

var unsafeName = regexp.MustCompile(`[^A-Za-z0-9_-]`)

// safeName makes a tool name the Messages API accepts: letters, digits, underscore and dash, at most 64.
func safeName(s string) string {
	s = unsafeName.ReplaceAllString(s, "_")
	if len(s) > 64 {
		s = s[:64]
	}
	return s
}

type remoteTool struct {
	c       *Client
	t       Tool
	name    string
	timeout time.Duration
}

func (r remoteTool) Name() string        { return r.name }
func (r remoteTool) Description() string { return r.t.Description }
func (r remoteTool) Schema() json.RawMessage {
	if len(r.t.InputSchema) == 0 {
		return json.RawMessage(`{"type":"object"}`)
	}
	return r.t.InputSchema
}

func (r remoteTool) Describe(in json.RawMessage) string {
	var b bytes.Buffer
	if json.Compact(&b, in) != nil {
		return string(in)
	}
	return truncate(b.String(), 100)
}

func (r remoteTool) Run(ctx context.Context, in json.RawMessage) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()
	res, err := r.c.CallTool(ctx, r.t.Name, in)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return "", fmt.Errorf("the %s server did not answer within %s", r.c.Info.Name, r.timeout)
		}
		return "", err
	}
	text := res.Text()
	if res.IsError {
		if text == "" {
			text = "the tool reported an error and said nothing more"
		}
		return "", errors.New(text)
	}
	if strings.TrimSpace(text) == "" {
		return "(no output)", nil
	}
	return text, nil
}

// confirmedTool adds agent.Previewer, which is what makes the agent ask first.
type confirmedTool struct{ remoteTool }

func (c confirmedTool) Preview(in json.RawMessage) (string, error) {
	return fmt.Sprintf("ask the %q MCP server to run %s with %s", c.c.Info.Name, c.t.Name, c.Describe(in)), nil
}
