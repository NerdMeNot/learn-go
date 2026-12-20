package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"
)

// ToolSpec is a tool a Server offers.
type ToolSpec struct {
	Name        string
	Description string // what it does, when to use it, where it works, what it does not do: this is all the model reads
	InputSchema json.RawMessage
	ReadOnly    bool // advertised as annotations.readOnlyHint: a hint for people and apps, not a guarantee
	// Handler runs the tool. args is a JSON object that has already been checked against InputSchema. A returned
	// error is a TOOL error: the call worked, the tool says no, and the text goes to whoever is reading (the model,
	// which may try again with something better). The handler must return soon after ctx ends.
	Handler func(ctx context.Context, args json.RawMessage) (string, error)
}

// Server answers MCP requests on a pair of pipes. The one rule of the stdio transport that matters more than
// any other: Serve writes only protocol messages to out, one per line. Everything else (logs, debugging) goes
// to stderr, because a stray line on stdout is not JSON and the client will give up on the connection.
type Server struct {
	Info ServerInfo
	// Drain, when true (the default of NewServer), makes Serve finish the requests it has already read when
	// the input ends, up to Grace, before it returns. With false it stops at once. That is how a server that
	// stops reading behaves: `echo '{...}' | server` prints nothing, because the pipe closed before the answer
	// was written. (The ai-mcp-server page pipes its requests with `; sleep 1` for what looks like this reason;
	// that is an inference from the page, not something tested here against the SDK server.)
	Drain bool
	Grace time.Duration
	// Logf receives diagnostics. Point it at stderr.
	Logf func(format string, args ...any)

	tools  []ToolSpec
	byName map[string]int
}

// NewServer makes a server with no tools.
func NewServer(name, version string) *Server {
	return &Server{Info: ServerInfo{name, version}, Drain: true, Grace: 5 * time.Second, byName: map[string]int{}}
}

// AddTool registers a tool. It panics on a mistake that is the programmer's: a duplicate name, or a schema
// that is not a JSON object.
func (s *Server) AddTool(t ToolSpec) {
	if t.Name == "" || t.Handler == nil {
		panic("mcp: a tool needs a name and a handler")
	}
	if _, dup := s.byName[t.Name]; dup {
		panic("mcp: two tools are called " + t.Name)
	}
	var sc map[string]any
	if json.Unmarshal(t.InputSchema, &sc) != nil || sc["type"] != "object" {
		panic("mcp: the input schema of " + t.Name + " must be a JSON object with type object")
	}
	s.byName[t.Name] = len(s.tools)
	s.tools = append(s.tools, t)
}

func (s *Server) logf(format string, args ...any) {
	if s.Logf != nil {
		s.Logf(format, args...)
	}
}

// Serve reads requests from in and writes replies to out until in ends or ctx does.
func (s *Server) Serve(ctx context.Context, in io.Reader, out io.Writer) error {
	c := &serveConn{s: s, out: out, inflight: map[string]context.CancelFunc{}}
	var cancelAll context.CancelFunc
	c.ctx, cancelAll = context.WithCancel(ctx)
	defer cancelAll()

	// Reading blocks, and a blocked read cannot be interrupted, so it gets a goroutine of its own.
	lines := make(chan []byte)
	go func() {
		defer close(lines)
		br := bufio.NewReaderSize(in, 64<<10)
		for {
			line, err := br.ReadBytes('\n')
			if len(bytes.TrimSpace(line)) > 0 {
				select {
				case lines <- bytes.TrimSpace(line):
				case <-c.ctx.Done():
					return
				}
			}
			if err != nil {
				return
			}
		}
	}()

loop:
	for {
		select {
		case line, ok := <-lines:
			if !ok {
				break loop
			}
			c.handle(line)
		case <-ctx.Done():
			break loop
		}
	}

	if s.Drain && ctx.Err() == nil {
		if !waitTimeout(&c.wg, s.Grace) {
			s.logf("%d request(s) still running %s after the input ended: cancelling them", c.running(), s.Grace)
		}
	}
	cancelAll()
	if !waitTimeout(&c.wg, 3*time.Second) {
		s.logf("a handler ignored cancellation and was left behind")
	}
	return ctx.Err()
}

func waitTimeout(wg *sync.WaitGroup, d time.Duration) bool {
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
		return true
	case <-time.After(d):
		return false
	}
}

// serveConn is the state of one Serve call.
type serveConn struct {
	s   *Server
	ctx context.Context
	wg  sync.WaitGroup

	wmu sync.Mutex
	out io.Writer

	mu       sync.Mutex
	inflight map[string]context.CancelFunc // request id -> cancel, so notifications/cancelled can find it
}

func (c *serveConn) running() int { c.mu.Lock(); defer c.mu.Unlock(); return len(c.inflight) }

// write sends one message as one line.
func (c *serveConn) write(v any) {
	b, err := json.Marshal(v)
	if err != nil {
		c.s.logf("could not encode a reply: %v", err)
		return
	}
	c.wmu.Lock()
	defer c.wmu.Unlock()
	if _, err := c.out.Write(append(b, '\n')); err != nil {
		c.s.logf("could not write a reply: %v", err)
	}
}

type reply struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *RPCError       `json:"error,omitempty"`
}

func (c *serveConn) fail(id json.RawMessage, code int, format string, args ...any) {
	if len(id) == 0 {
		id = json.RawMessage("null")
	}
	c.write(reply{JSONRPC: "2.0", ID: id, Error: &RPCError{Code: code, Message: fmt.Sprintf(format, args...)}})
}

func (c *serveConn) handle(line []byte) {
	if line[0] == '[' {
		c.fail(nil, CodeInvalidRequest, "batches are not supported")
		return
	}
	var m message
	if err := json.Unmarshal(line, &m); err != nil {
		c.fail(nil, CodeParseError, "parse error: %v", err)
		return
	}
	if m.Method == "" { // a response to a request of ours: we never make any
		return
	}
	if !m.hasID() { // a notification: nobody gets a reply, whatever happens
		c.notification(m)
		return
	}
	key := string(bytes.TrimSpace(m.ID))
	rctx, cancel := context.WithCancel(c.ctx)
	c.mu.Lock()
	c.inflight[key] = cancel
	c.mu.Unlock()
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		defer func() {
			c.mu.Lock()
			delete(c.inflight, key)
			c.mu.Unlock()
			cancel()
		}()
		res, rerr := c.request(rctx, m)
		if rctx.Err() != nil {
			return // cancelled: the spec says a cancelled request gets no reply
		}
		if rerr != nil {
			c.fail(m.ID, rerr.Code, "%s", rerr.Message)
			return
		}
		c.write(reply{JSONRPC: "2.0", ID: m.ID, Result: res})
	}()
}

func (c *serveConn) notification(m message) {
	switch m.Method {
	case "notifications/cancelled":
		var p struct {
			RequestID json.RawMessage `json:"requestId"`
			Reason    string          `json:"reason"`
		}
		if json.Unmarshal(m.Params, &p) != nil {
			return
		}
		c.mu.Lock()
		cancel := c.inflight[string(bytes.TrimSpace(p.RequestID))]
		c.mu.Unlock()
		if cancel != nil {
			c.s.logf("request %s cancelled by the client (%s)", p.RequestID, p.Reason)
			cancel()
		}
	case "notifications/initialized":
	default:
		// Other notifications are ignored, as the spec allows.
	}
}

// paramsMeta returns params._meta's protocol version, which a request of the 2026-07-28 style carries.
func paramsVersion(params json.RawMessage) string {
	var p struct {
		Meta map[string]json.RawMessage `json:"_meta"`
	}
	json.Unmarshal(params, &p)
	var v string
	json.Unmarshal(p.Meta[metaVersion], &v)
	return v
}

func (c *serveConn) request(ctx context.Context, m message) (any, *RPCError) {
	s := c.s
	modern := paramsVersion(m.Params) != ""
	finish := func(res map[string]any) map[string]any {
		if modern { // the newer revision marks every result, and says which server answered
			res["resultType"] = "complete"
			res["_meta"] = map[string]any{metaServer: s.Info}
		}
		return res
	}
	switch m.Method {
	case "initialize":
		var p struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		json.Unmarshal(m.Params, &p)
		version := Supported[0] // a version we do not know: answer with ours, and the client decides whether to stay
		for _, v := range Supported {
			if v == p.ProtocolVersion {
				version = v
			}
		}
		return map[string]any{
			"protocolVersion": version,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      s.Info,
		}, nil
	case "server/discover":
		return finish(map[string]any{
			"ttlMs": 0, "cacheScope": "public",
			"supportedVersions": append([]string{"2026-07-28"}, Supported...),
			"capabilities":      map[string]any{"tools": map[string]any{}},
		}), nil
	case "ping":
		return finish(map[string]any{}), nil
	case "tools/list":
		list := []Tool{}
		for _, t := range s.tools {
			tool := Tool{Name: t.Name, Description: t.Description, InputSchema: t.InputSchema}
			if t.ReadOnly {
				yes := true
				tool.Annotations = &Annotations{ReadOnlyHint: &yes}
			}
			list = append(list, tool)
		}
		return finish(map[string]any{"tools": list}), nil
	case "tools/call":
		var p struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil || p.Name == "" {
			return nil, &RPCError{Code: CodeInvalidParams, Message: "tools/call needs a name"}
		}
		i, ok := s.byName[p.Name]
		if !ok {
			// A protocol error: there is no such tool, and asking differently would not help.
			return nil, &RPCError{Code: CodeInvalidParams, Message: "unknown tool: " + p.Name}
		}
		t := s.tools[i]
		args := bytes.TrimSpace(p.Arguments)
		if len(args) == 0 || string(args) == "null" {
			args = []byte("{}")
		}
		// A tool error: the call is well-formed enough to run, and asking differently could fix it, so the
		// model gets to read what is wrong.
		if msg := validate(t.InputSchema, args); msg != "" {
			return finish(toolResult("invalid arguments: "+msg, true)), nil
		}
		text, err := s.runHandler(ctx, t, args)
		if err != nil {
			if text != "" {
				text += "\n"
			}
			return finish(toolResult(text+err.Error(), true)), nil
		}
		return finish(toolResult(text, false)), nil
	}
	return nil, &RPCError{Code: CodeMethodNotFound, Message: "method not found: " + m.Method}
}

func toolResult(text string, isErr bool) map[string]any {
	res := map[string]any{"content": []Content{{Type: "text", Text: text}}}
	if isErr {
		res["isError"] = true
	}
	return res
}

func (s *Server) runHandler(ctx context.Context, t ToolSpec, args json.RawMessage) (text string, err error) {
	defer func() {
		if r := recover(); r != nil {
			s.logf("tool %s panicked: %v", t.Name, r)
			err = fmt.Errorf("the tool crashed: %v", r)
		}
	}()
	return t.Handler(ctx, args)
}

// ---- argument checking

// validate checks arguments against the part of JSON Schema that tools use: type, properties, required,
// enum, additionalProperties: false. It returns "" when they are fine, or a sentence that says what is
// wrong, written for the model to read.
func validate(schema, args json.RawMessage) string {
	var sc struct {
		Properties map[string]json.RawMessage `json:"properties"`
		Required   []string                   `json:"required"`
		Additional *bool                      `json:"additionalProperties"`
	}
	json.Unmarshal(schema, &sc)
	dec := json.NewDecoder(bytes.NewReader(args))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return "the arguments are not valid JSON"
	}
	obj, ok := v.(map[string]any)
	if !ok {
		return "the arguments must be a JSON object"
	}
	for _, name := range sc.Required {
		if _, ok := obj[name]; !ok {
			return fmt.Sprintf("missing required argument %q", name)
		}
	}
	for name, val := range obj {
		prop, known := sc.Properties[name]
		if !known {
			if sc.Additional != nil && !*sc.Additional {
				return fmt.Sprintf("unexpected argument %q", name)
			}
			continue
		}
		var ps struct {
			Type string `json:"type"`
			Enum []any  `json:"enum"`
		}
		json.Unmarshal(prop, &ps)
		if ps.Type != "" && !hasType(val, ps.Type) {
			return fmt.Sprintf("argument %q must be %s, got %s", name, article(ps.Type), typeName(val))
		}
		if len(ps.Enum) > 0 {
			found := false
			for _, e := range ps.Enum {
				if fmt.Sprint(e) == fmt.Sprint(val) {
					found = true
				}
			}
			if !found {
				return fmt.Sprintf("argument %q must be one of %v", name, ps.Enum)
			}
		}
	}
	return ""
}

func typeName(v any) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case bool:
		return "a boolean"
	case json.Number:
		if _, err := x.Int64(); err == nil {
			return "an integer"
		}
		return "a number"
	case string:
		return "a string"
	case []any:
		return "an array"
	}
	return "an object"
}

func article(t string) string {
	if strings.ContainsAny(t[:1], "aeiou") {
		return "an " + t
	}
	return "a " + t
}

func hasType(v any, want string) bool {
	switch want {
	case "string":
		_, ok := v.(string)
		return ok
	case "boolean":
		_, ok := v.(bool)
		return ok
	case "integer":
		n, ok := v.(json.Number)
		if !ok {
			return false
		}
		_, err := n.Int64()
		return err == nil
	case "number":
		_, ok := v.(json.Number)
		return ok
	case "array":
		_, ok := v.([]any)
		return ok
	case "object":
		_, ok := v.(map[string]any)
		return ok
	case "null":
		return v == nil
	}
	return true
}
