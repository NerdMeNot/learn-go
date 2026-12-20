package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// pipeRig connects a Client to a Server in one process. The server's reading side is the client's writing side.
type pipeRig struct {
	c        *Client
	srv      *Server
	done     chan error
	logs     chan string
	cancel   context.CancelFunc
	toServer io.WriteCloser
}

func newPipeRig(t *testing.T, setup func(*Server)) *pipeRig {
	t.Helper()
	srv := NewServer("test", "v1")
	logs := make(chan string, 100)
	srv.Logf = func(f string, a ...any) {
		select {
		case logs <- strings.TrimSpace(f):
		default:
		}
	}
	setup(srv)
	toServerR, toServerW := io.Pipe()
	toClientR, toClientW := io.Pipe()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		err := srv.Serve(ctx, toServerR, toClientW)
		toClientW.Close()
		done <- err
	}()
	c := NewClient(toClientR, toServerW)
	t.Cleanup(func() {
		c.Close()
		cancel()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Error("Serve did not return")
		}
	})
	return &pipeRig{c: c, srv: srv, done: done, logs: logs, cancel: cancel, toServer: toServerW}
}

func schema(props string, required ...string) json.RawMessage {
	req, _ := json.Marshal(required)
	return json.RawMessage(`{"type":"object","properties":{` + props + `},"required":` + string(req) + `,"additionalProperties":false}`)
}

func echoTool() ToolSpec {
	return ToolSpec{
		Name: "echo", Description: "echoes", ReadOnly: true,
		InputSchema: schema(`"text":{"type":"string"},"times":{"type":"integer"},"mode":{"type":"string","enum":["a","b"]}`, "text"),
		Handler: func(_ context.Context, args json.RawMessage) (string, error) {
			var a struct{ Text string }
			json.Unmarshal(args, &a)
			if a.Text == "fail" {
				return "", errors.New("it failed, try something else")
			}
			if a.Text == "panic" {
				panic("kaboom")
			}
			return "echo: " + a.Text, nil
		},
	}
}

var bg = context.Background()

func TestHandshakeListCall(t *testing.T) {
	r := newPipeRig(t, func(s *Server) { s.AddTool(echoTool()) })
	if err := r.c.Initialize(bg); err != nil {
		t.Fatal(err)
	}
	if r.c.Info.Name != "test" || r.c.ProtocolVersion != "2025-11-25" {
		t.Errorf("info=%+v version=%s", r.c.Info, r.c.ProtocolVersion)
	}
	tools, err := r.c.ListTools(bg)
	if err != nil || len(tools) != 1 || tools[0].Name != "echo" || !tools[0].ReadOnly() {
		t.Fatalf("tools=%+v err=%v", tools, err)
	}
	res, err := r.c.CallTool(bg, "echo", json.RawMessage(`{"text":"hi"}`))
	if err != nil || res.IsError || res.Text() != "echo: hi" {
		t.Errorf("res=%+v err=%v", res, err)
	}
}

// A tool that fails is a RESULT with isError: the model reads it. A request that is broken is a protocol ERROR.
func TestToolErrorsAndProtocolErrors(t *testing.T) {
	r := newPipeRig(t, func(s *Server) { s.AddTool(echoTool()) })
	r.c.Initialize(bg)

	toolErrors := map[string]string{
		`{"text":"fail"}`:            "it failed, try something else",
		`{"text":"panic"}`:           "the tool crashed: kaboom",
		`{}`:                         `missing required argument "text"`,
		`{"text":5}`:                 `argument "text" must be a string, got an integer`,
		`{"text":"x","times":"two"}`: `argument "times" must be an integer, got a string`,
		`{"text":"x","times":1.5}`:   `argument "times" must be an integer, got a number`,
		`{"text":"x","mode":"c"}`:    `must be one of [a b]`,
		`{"text":"x","extra":true}`:  `unexpected argument "extra"`,
		`[1,2]`:                      `must be a JSON object`,
	}
	for args, want := range toolErrors {
		res, err := r.c.CallTool(bg, "echo", json.RawMessage(args))
		if err != nil {
			t.Errorf("%s: a tool failure must not be a protocol error: %v", args, err)
			continue
		}
		if !res.IsError || !strings.Contains(res.Text(), want) {
			t.Errorf("%s: res=%+v, want an error result containing %q", args, res, want)
		}
	}
	// null or missing arguments are the empty object, which then fails for the missing argument, not for being null.
	if res, _ := r.c.CallTool(bg, "echo", json.RawMessage(`null`)); !strings.Contains(res.Text(), "missing required") {
		t.Errorf("null arguments: %+v", res)
	}

	_, err := r.c.CallTool(bg, "nothing", nil)
	var rpc *RPCError
	if !errors.As(err, &rpc) || rpc.Code != CodeInvalidParams || !strings.Contains(rpc.Message, "unknown tool") {
		t.Errorf("unknown tool: err=%v", err)
	}
	_, err = r.c.call(bg, "resources/list", map[string]any{})
	if !errors.As(err, &rpc) || rpc.Code != CodeMethodNotFound {
		t.Errorf("unknown method: err=%v", err)
	}
	// And the server is still fine after all of that.
	if res, err := r.c.CallTool(bg, "echo", json.RawMessage(`{"text":"still here"}`)); err != nil || res.Text() != "echo: still here" {
		t.Errorf("res=%+v err=%v", res, err)
	}
}

func TestCancellationReachesTheHandler(t *testing.T) {
	started := make(chan struct{})
	stopped := make(chan error, 1)
	r := newPipeRig(t, func(s *Server) {
		s.AddTool(ToolSpec{Name: "wait", InputSchema: schema(``), Handler: func(ctx context.Context, _ json.RawMessage) (string, error) {
			close(started)
			<-ctx.Done()
			stopped <- ctx.Err()
			return "", ctx.Err()
		}})
	})
	r.c.Initialize(bg)
	ctx, cancel := context.WithCancel(bg)
	errc := make(chan error, 1)
	go func() { _, err := r.c.CallTool(ctx, "wait", nil); errc <- err }()
	<-started
	cancel()
	if err := <-errc; !errors.Is(err, context.Canceled) {
		t.Errorf("client err = %v", err)
	}
	select {
	case err := <-stopped:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("handler err = %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the handler was never told: notifications/cancelled did not arrive")
	}
}

func TestRequestsRunConcurrently(t *testing.T) {
	var running, peak atomic.Int32
	r := newPipeRig(t, func(s *Server) {
		s.AddTool(ToolSpec{Name: "slow", InputSchema: schema(``), Handler: func(context.Context, json.RawMessage) (string, error) {
			n := running.Add(1)
			for {
				p := peak.Load()
				if n <= p || peak.CompareAndSwap(p, n) {
					break
				}
			}
			time.Sleep(150 * time.Millisecond)
			running.Add(-1)
			return "ok", nil
		}})
	})
	r.c.Initialize(bg)
	start := time.Now()
	errs := make(chan error, 4)
	for i := 0; i < 4; i++ {
		go func() { _, err := r.c.CallTool(bg, "slow", nil); errs <- err }()
	}
	for i := 0; i < 4; i++ {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
	if peak.Load() < 3 || time.Since(start) > 450*time.Millisecond {
		t.Errorf("peak %d, took %v: a slow call must not hold up the others", peak.Load(), time.Since(start))
	}
}

// raw talks to a server with hand-written lines, like a hostile or sloppy client.
func raw(t *testing.T, setup func(*Server), lines ...string) []map[string]any {
	t.Helper()
	srv := NewServer("test", "v1")
	setup(srv)
	var out strings.Builder
	if err := srv.Serve(bg, strings.NewReader(strings.Join(lines, "\n")+"\n"), &out); err != nil {
		t.Fatal(err)
	}
	var msgs []map[string]any
	sc := bufio.NewScanner(strings.NewReader(out.String()))
	for sc.Scan() {
		var m map[string]any
		if err := json.Unmarshal(sc.Bytes(), &m); err != nil {
			t.Fatalf("the server wrote a line that is not JSON: %q", sc.Text())
		}
		msgs = append(msgs, m)
	}
	return msgs
}

func TestWireDetails(t *testing.T) {
	msgs := raw(t, func(s *Server) { s.AddTool(echoTool()) },
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`this is not json`,
		`[{"jsonrpc":"2.0","id":2,"method":"ping"}]`,
		`{"jsonrpc":"2.0","id":3,"method":"nope"}`,
		`{"jsonrpc":"2.0","method":"nope/notification"}`, // a notification gets no answer, whatever it is
	)
	byID := map[string]map[string]any{}
	for _, m := range msgs {
		byID[string(mustJSON(m["id"]))] = m
	}
	if len(msgs) != 4 {
		t.Fatalf("%d messages, want 4 (initialize, parse error, batch refused, method not found): %v", len(msgs), msgs)
	}
	if r := byID["1"]["result"].(map[string]any); r["protocolVersion"] != "2025-06-18" {
		t.Errorf("the server should answer with the version the client asked for, when it knows it: %v", r)
	}
	if byID["null"] == nil {
		t.Error("a line that is not JSON should get a parse error with id null")
	}
	if e := byID["3"]["error"].(map[string]any); e["code"].(float64) != CodeMethodNotFound {
		t.Errorf("error = %v", e)
	}
}

func mustJSON(v any) []byte { b, _ := json.Marshal(v); return b }

// The newer revision's style, copied from what the official SDK server sends.
func TestStatelessRequests(t *testing.T) {
	meta := `"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{}}`
	msgs := raw(t, func(s *Server) { s.AddTool(echoTool()) },
		`{"jsonrpc":"2.0","id":1,"method":"server/discover","params":{`+meta+`}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{`+meta+`}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"echo","arguments":{"text":"x"},`+meta+`}}`,
	)
	for _, m := range msgs {
		res := m["result"].(map[string]any)
		if res["resultType"] != "complete" {
			t.Errorf("%v: results of the newer revision say resultType complete", m)
		}
		if res["_meta"].(map[string]any)["io.modelcontextprotocol/serverInfo"].(map[string]any)["name"] != "test" {
			t.Errorf("%v: no serverInfo in _meta", m)
		}
		if m["id"].(float64) == 1 {
			v := res["supportedVersions"].([]any)
			if v[0] != "2026-07-28" || v[1] != "2025-11-25" {
				t.Errorf("supportedVersions = %v", v)
			}
		}
	}
	// Without the _meta marker, a result has none of that.
	msgs = raw(t, func(s *Server) {}, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	if _, has := msgs[0]["result"].(map[string]any)["resultType"]; has {
		t.Error("the older revision's results have no resultType")
	}
}

func TestDrainFinishesWhatWasAsked(t *testing.T) {
	// Input ends right after the request: `printf '{...}' | server`. A server that stops reading stops at once.
	slow := func(s *Server) {
		s.AddTool(ToolSpec{Name: "t", InputSchema: schema(``), Handler: func(context.Context, json.RawMessage) (string, error) {
			time.Sleep(100 * time.Millisecond)
			return "done", nil
		}})
	}
	line := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"t","arguments":{}}}`
	if msgs := raw(t, slow, line); len(msgs) != 1 {
		t.Errorf("with Drain the answer must still be written: %v", msgs)
	}
	srv := NewServer("x", "1")
	srv.Drain = false
	slow(srv)
	var out strings.Builder
	srv.Serve(bg, strings.NewReader(line+"\n"), &out)
	if out.Len() != 0 {
		t.Errorf("without Drain nothing is written: %q", out.String())
	}
}

func TestSlowHandlerIsCancelledWhenGraceRunsOut(t *testing.T) {
	srv := NewServer("x", "1")
	srv.Grace = 100 * time.Millisecond
	srv.AddTool(ToolSpec{Name: "t", InputSchema: schema(``), Handler: func(ctx context.Context, _ json.RawMessage) (string, error) {
		<-ctx.Done()
		return "", ctx.Err()
	}})
	start := time.Now()
	srv.Serve(bg, strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"t","arguments":{}}}`+"\n"), io.Discard)
	if time.Since(start) > 2*time.Second {
		t.Errorf("Serve took %v", time.Since(start))
	}
}

func TestAddToolMistakesPanic(t *testing.T) {
	for name, spec := range map[string]ToolSpec{
		"no handler":      {Name: "a", InputSchema: schema(``)},
		"bad schema":      {Name: "b", InputSchema: json.RawMessage(`{"type":"string"}`), Handler: echoTool().Handler},
		"schema not json": {Name: "c", InputSchema: json.RawMessage(`nope`), Handler: echoTool().Handler},
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: no panic", name)
				}
			}()
			NewServer("x", "1").AddTool(spec)
		}()
	}
	s := NewServer("x", "1")
	s.AddTool(echoTool())
	defer func() {
		if recover() == nil {
			t.Error("two tools with one name were accepted")
		}
	}()
	s.AddTool(echoTool())
}

func TestInitializeRefusesAnUnknownVersion(t *testing.T) {
	pr, pw := io.Pipe()
	cr, cw := io.Pipe()
	go func() {
		br := bufio.NewReader(pr)
		line, _ := br.ReadBytes('\n')
		var m message
		json.Unmarshal(line, &m)
		cw.Write([]byte(`{"jsonrpc":"2.0","id":` + string(m.ID) + `,"result":{"protocolVersion":"1999-01-01","serverInfo":{"name":"old"}}}` + "\n"))
	}()
	c := NewClient(cr, pw)
	defer c.Close()
	if err := c.Initialize(bg); err == nil || !strings.Contains(err.Error(), "1999-01-01") {
		t.Errorf("err = %v", err)
	}
}

func TestPendingCallsFailWhenTheServerGoes(t *testing.T) {
	pr, pw := io.Pipe()
	cr, cw := io.Pipe()
	go io.Copy(io.Discard, pr)
	c := NewClient(cr, pw)
	defer c.Close()
	errc := make(chan error, 1)
	go func() { _, err := c.ListTools(bg); errc <- err }()
	time.Sleep(50 * time.Millisecond)
	cw.Close() // the server's stdout closed
	select {
	case err := <-errc:
		if !errors.Is(err, ErrServerGone) {
			t.Errorf("err = %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("a call waits forever on a server that is gone")
	}
	if _, err := c.ListTools(bg); !errors.Is(err, ErrServerGone) {
		t.Errorf("later calls: %v", err)
	}
}

func TestNonProtocolOutputBreaksTheConnection(t *testing.T) {
	pr, pw := io.Pipe()
	cr, cw := io.Pipe()
	go io.Copy(io.Discard, pr)
	c := NewClient(cr, pw)
	defer c.Close()
	go func() { time.Sleep(30 * time.Millisecond); cw.Write([]byte("Starting server on :8080...\n")) }()
	_, err := c.ListTools(bg)
	if !errors.Is(err, ErrNotProtocol) || !strings.Contains(err.Error(), "Starting server") {
		t.Errorf("err = %v", err)
	}
}
