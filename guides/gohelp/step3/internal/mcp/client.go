package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"
)

// Errors a Client can return, for errors.Is.
var (
	// ErrNotProtocol: the server wrote something to stdout that is not a JSON-RPC message. On the stdio
	// transport stdout IS the protocol, so one stray fmt.Println breaks the connection.
	ErrNotProtocol = errors.New("the server wrote something to stdout that is not JSON")
	// ErrServerGone: the server's stdout closed: it exited, or crashed.
	ErrServerGone = errors.New("the server has gone")
)

// Command says how to start a server.
type Command struct {
	Path string
	Args []string
	Dir  string
	Env  []string  // nil: this program's environment
	Log  io.Writer // where the server's stderr lines go; nil: os.Stderr
}

// Client is the other end of a stdio MCP server. It is safe for concurrent use: calls are matched with their
// replies by id.
type Client struct {
	Info            ServerInfo // who the server says it is, after Initialize
	ProtocolVersion string     // what the server answered the handshake with

	w    io.WriteCloser
	wmu  sync.Mutex
	next int64

	mu      sync.Mutex
	pending map[int64]chan message
	failure error // why the connection is unusable, once it is

	done chan struct{} // closed when the reader has stopped

	cmd       *exec.Cmd // nil when built with NewClient
	waited    chan struct{}
	closeOnce sync.Once
}

// NewClient talks over a pair of streams: r is what the server writes, w is what it reads. Call Initialize next.
// It is for tests and for in-process servers; Start is the usual way.
func NewClient(r io.Reader, w io.WriteCloser) *Client {
	c := &Client{w: w, pending: map[int64]chan message{}, done: make(chan struct{})}
	go c.readLoop(r)
	return c
}

// Start runs the server as a subprocess, does the handshake and returns the client. The server gets a process
// group of its own, so that Close can stop it and everything it started (go doc starts helpers).
// ctx covers the handshake only; the process lives until Close.
func Start(ctx context.Context, cmd Command) (*Client, error) {
	ex := exec.Command(cmd.Path, cmd.Args...)
	ex.Dir, ex.Env = cmd.Dir, cmd.Env
	ex.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	logw := cmd.Log
	if logw == nil {
		logw = os.Stderr
	}
	ex.Stderr = logw // like a real client: the server's log lines go to the person, not into the protocol
	stdin, err := ex.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := ex.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := ex.Start(); err != nil {
		return nil, fmt.Errorf("starting %s: %w", cmd.Path, err)
	}
	c := NewClient(stdout, stdin)
	c.cmd = ex
	c.waited = make(chan struct{})
	go func() { ex.Wait(); close(c.waited) }()
	if err := c.Initialize(ctx); err != nil {
		c.Close()
		return nil, fmt.Errorf("%s: %w", cmd.Path, err)
	}
	return c, nil
}

func (c *Client) readLoop(r io.Reader) {
	defer close(c.done)
	br := bufio.NewReaderSize(r, 64<<10)
	for {
		line, err := br.ReadBytes('\n')
		if t := bytes.TrimSpace(line); len(t) > 0 {
			var m message
			if jerr := json.Unmarshal(t, &m); jerr != nil || (m.Method == "" && !m.hasID()) {
				c.fail(fmt.Errorf("%w: %q", ErrNotProtocol, truncate(string(t), 80)))
				return
			}
			c.dispatch(m)
		}
		if err != nil {
			c.fail(ErrServerGone)
			return
		}
	}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

// fail makes every waiting and future call return err.
func (c *Client) fail(err error) {
	c.mu.Lock()
	if c.failure == nil {
		c.failure = err
	}
	c.mu.Unlock()
}

func (c *Client) dispatch(m message) {
	switch {
	case m.Method == "": // a response
		var id int64
		if json.Unmarshal(m.ID, &id) != nil {
			return
		}
		c.mu.Lock()
		ch := c.pending[id]
		delete(c.pending, id)
		c.mu.Unlock()
		if ch != nil {
			ch <- m
		}
	case m.hasID(): // a request from the server. We offer no roots, no sampling: say so, politely.
		if m.Method == "ping" {
			c.send(map[string]any{"jsonrpc": "2.0", "id": m.ID, "result": map[string]any{}})
			return
		}
		c.send(map[string]any{"jsonrpc": "2.0", "id": m.ID, "error": &RPCError{Code: CodeMethodNotFound, Message: "this client does not handle " + m.Method}})
	default:
		// A notification (logging, progress, list changed): nothing here listens.
	}
}

func (c *Client) send(v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	c.wmu.Lock()
	defer c.wmu.Unlock()
	_, err = c.w.Write(append(b, '\n'))
	return err
}

// call sends a request and waits for its reply, for ctx, or for the connection to break.
func (c *Client) call(ctx context.Context, method string, params any) (json.RawMessage, error) {
	c.mu.Lock()
	if c.failure != nil {
		err := c.failure
		c.mu.Unlock()
		return nil, err
	}
	c.next++
	id := c.next
	ch := make(chan message, 1)
	c.pending[id] = ch
	c.mu.Unlock()

	if err := c.send(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params}); err != nil {
		c.forget(id)
		return nil, fmt.Errorf("%w (%v)", ErrServerGone, err)
	}
	select {
	case m := <-ch:
		if m.Error != nil {
			return nil, m.Error
		}
		return m.Result, nil
	case <-ctx.Done():
		c.forget(id)
		// Tell the server we no longer care, so it can stop the work. It is a notification: no reply.
		c.send(map[string]any{"jsonrpc": "2.0", "method": "notifications/cancelled", "params": map[string]any{"requestId": id, "reason": fmt.Sprint(context.Cause(ctx))}})
		return nil, context.Cause(ctx)
	case <-c.done:
		c.forget(id)
		c.mu.Lock()
		err := c.failure
		c.mu.Unlock()
		if err == nil {
			err = ErrServerGone
		}
		return nil, err
	}
}

func (c *Client) forget(id int64) {
	c.mu.Lock()
	delete(c.pending, id)
	c.mu.Unlock()
}

// Initialize does the handshake: initialize, then notifications/initialized.
func (c *Client) Initialize(ctx context.Context) error {
	raw, err := c.call(ctx, "initialize", map[string]any{
		"protocolVersion": ClientVersion,
		"capabilities":    map[string]any{},
		"clientInfo":      ServerInfo{"gohelp", "0.1"},
	})
	if err != nil {
		return fmt.Errorf("initialize: %w", err)
	}
	var res struct {
		ProtocolVersion string     `json:"protocolVersion"`
		ServerInfo      ServerInfo `json:"serverInfo"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		return fmt.Errorf("initialize: %w", err)
	}
	ok := false
	for _, v := range Supported {
		ok = ok || v == res.ProtocolVersion
	}
	if !ok { // the server answered with a version we do not speak: the spec says the client should leave
		return fmt.Errorf("the server speaks protocol version %q, which this client does not", res.ProtocolVersion)
	}
	c.Info, c.ProtocolVersion = res.ServerInfo, res.ProtocolVersion
	return c.send(map[string]any{"jsonrpc": "2.0", "method": "notifications/initialized"})
}

// ListTools returns the server's tools, following pagination.
func (c *Client) ListTools(ctx context.Context) ([]Tool, error) {
	var all []Tool
	cursor := ""
	for page := 0; page < 100; page++ {
		params := map[string]any{}
		if cursor != "" {
			params["cursor"] = cursor
		}
		raw, err := c.call(ctx, "tools/list", params)
		if err != nil {
			return nil, fmt.Errorf("tools/list: %w", err)
		}
		var res struct {
			Tools      []Tool `json:"tools"`
			NextCursor string `json:"nextCursor"`
		}
		if err := json.Unmarshal(raw, &res); err != nil {
			return nil, fmt.Errorf("tools/list: %w", err)
		}
		all = append(all, res.Tools...)
		if res.NextCursor == "" {
			return all, nil
		}
		cursor = res.NextCursor
	}
	return nil, errors.New("tools/list: more than 100 pages")
}

// CallTool runs a tool. A tool that fails comes back as a CallResult with IsError set, and a nil error: the
// call itself worked. A non-nil error is a protocol failure (no such tool, a dead server), the context ending,
// or a broken connection. When ctx ends the server is told with notifications/cancelled.
func (c *Client) CallTool(ctx context.Context, name string, args json.RawMessage) (CallResult, error) {
	if len(args) == 0 {
		args = json.RawMessage(`{}`)
	}
	raw, err := c.call(ctx, "tools/call", map[string]any{"name": name, "arguments": args})
	if err != nil {
		return CallResult{}, err
	}
	var res CallResult
	if err := json.Unmarshal(raw, &res); err != nil {
		return CallResult{}, fmt.Errorf("tools/call: %w", err)
	}
	return res, nil
}

// Close ends the connection: stdin is closed (the server's cue to leave), and a server that does not leave
// within a couple of seconds is killed, along with everything it started.
func (c *Client) Close() error {
	c.closeOnce.Do(func() {
		c.w.Close()
		if c.cmd == nil {
			return
		}
		select {
		case <-c.waited:
		case <-time.After(2 * time.Second):
			syscall.Kill(-c.cmd.Process.Pid, syscall.SIGKILL)
			<-c.waited
		}
	})
	return nil
}
