package mcp

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"gohelp/internal/agent"
)

func TestAgentToolsTurnServerToolsIntoAgentTools(t *testing.T) {
	r := newPipeRig(t, func(s *Server) {
		s.AddTool(echoTool()) // read only
		s.AddTool(ToolSpec{Name: "delete all!", InputSchema: schema(``), Handler: func(context.Context, json.RawMessage) (string, error) {
			return "", nil
		}})
	})
	if err := r.c.Initialize(bg); err != nil {
		t.Fatal(err)
	}
	ts, err := r.c.AgentTools(bg, time.Second)
	if err != nil || len(ts) != 2 {
		t.Fatalf("tools=%v err=%v", ts, err)
	}
	reg := agent.NewRegistry(ts...)
	if got := strings.Join(reg.Names(), ","); got != "mcp__test__echo,mcp__test__delete_all_" {
		t.Errorf("names = %s (the API accepts letters, digits, _ and -)", got)
	}

	read, _ := reg.Get("mcp__test__echo")
	if _, asks := read.(agent.Previewer); asks {
		t.Error("a tool marked read-only was made to ask")
	}
	out, err := read.Run(bg, json.RawMessage(`{"text":"hi"}`))
	if err != nil || out != "echo: hi" {
		t.Errorf("out=%q err=%v", out, err)
	}
	// A failing tool is an error the loop turns into is_error for the model.
	if _, err := read.Run(bg, json.RawMessage(`{"text":"fail"}`)); err == nil || err.Error() != "it failed, try something else" {
		t.Errorf("err = %v", err)
	}

	write, _ := reg.Get("mcp__test__delete_all_")
	p, ok := write.(agent.Previewer)
	if !ok {
		t.Fatal("a tool nobody vouched for must be confirmed first")
	}
	if prev, _ := p.Preview(json.RawMessage(`{ }`)); !strings.Contains(prev, `"test" MCP server`) || !strings.Contains(prev, "delete all!") {
		t.Errorf("preview = %q", prev)
	}
	if def := reg.Defs(); len(def) != 2 || !strings.Contains(string(def[0].InputSchema), `"required"`) {
		t.Errorf("defs = %+v", def)
	}
}

func TestACallThatTakesTooLongIsGivenUpOn(t *testing.T) {
	stopped := make(chan struct{})
	r := newPipeRig(t, func(s *Server) {
		s.AddTool(ToolSpec{Name: "hang", ReadOnly: true, InputSchema: schema(``), Handler: func(ctx context.Context, _ json.RawMessage) (string, error) {
			<-ctx.Done()
			close(stopped)
			return "", ctx.Err()
		}})
	})
	r.c.Initialize(bg)
	ts, _ := r.c.AgentTools(bg, 200*time.Millisecond)
	_, err := ts[0].Run(bg, nil)
	if err == nil || !strings.Contains(err.Error(), "did not answer within 200ms") {
		t.Errorf("err = %v", err)
	}
	select {
	case <-stopped:
	case <-time.After(2 * time.Second):
		t.Error("the server was not told to stop")
	}
}

func TestSafeName(t *testing.T) {
	if got := safeName("mcp__a.b__c d"); got != "mcp__a_b__c_d" {
		t.Error(got)
	}
	if got := safeName(strings.Repeat("x", 100)); len(got) != 64 {
		t.Error(len(got))
	}
}
