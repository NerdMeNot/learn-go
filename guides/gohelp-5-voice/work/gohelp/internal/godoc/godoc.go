// Package godoc is the go_doc tool: it shows what `go doc` prints, for a model that is about to write code
// against an API and would otherwise go by memory. It is a plain ToolSpec, so any MCP server can offer it.
//
// Everything a model sends is hostile until proven otherwise. Here that means: the symbol is matched against
// a short whitelist of characters (so it cannot be a flag: nothing starting with "-"), is put after "--" as
// well, and the directory is resolved through an os.Root, so ".." and symlinks that lead out of the allowed
// folder are refused by the operating system's own resolution and not by string checks that can be fooled.
package godoc

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"

	"gohelp/internal/agent"
	"gohelp/internal/mcp"
	"gohelp/internal/tools"
)

// Description is what the model reads. It says what the tool does, when to use it, where it works and what
// it does not do.
const Description = "Shows the documentation of a Go package, type, function or method, exactly as the `go doc` command prints it from the real source: signatures and doc comments. " +
	"Use it before writing code that calls a Go API, instead of relying on memory of what the API looks like. " +
	"It works for the standard library and for packages of the module in `dir`. " +
	"It only reads documentation: it does not build, run or change anything, and it does not print function bodies."

// Schema is the tool's input schema.
const Schema = `{
  "type": "object",
  "properties": {
    "symbol": {"type": "string", "description": "What to look up: a package (net/http), a package and a symbol (net/http.Client), or a method (net/http.Client.Do). Standard library or a package of the module in dir."},
    "dir": {"type": "string", "description": "Folder of the Go module to look up in, relative to the allowed root. Only needed for packages that are not in the standard library. Defaults to the root."}
  },
  "required": ["symbol"],
  "additionalProperties": false
}`

var symbolRE = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_./-]*$`)

// Options tune the tool.
type Options struct {
	Timeout time.Duration // for the go doc process; default 20s
	GoBin   string        // the go command; default "go" from PATH
	MaxOut  int           // bytes of output returned; default 60000 (the head and the tail are kept)
}

// Tool returns the go_doc tool for the folder at rootPath: dir arguments are looked up inside it and nowhere else.
// The returned function releases the root; call it when the server ends.
func Tool(rootPath string, opt Options) (mcp.ToolSpec, func() error, error) {
	t, err := newTool(rootPath, opt)
	if err != nil {
		return mcp.ToolSpec{}, nil, err
	}
	return mcp.ToolSpec{
		Name:        "go_doc",
		Description: Description,
		InputSchema: json.RawMessage(Schema),
		ReadOnly:    true,
		Handler:     t.handle,
	}, t.root.Close, nil
}

func newTool(rootPath string, opt Options) (*tool, error) {
	abs, err := filepath.Abs(rootPath)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(abs)
	if err != nil {
		return nil, err
	}
	if opt.Timeout <= 0 {
		opt.Timeout = 20 * time.Second
	}
	if opt.GoBin == "" {
		opt.GoBin = "go"
	}
	if opt.MaxOut <= 0 {
		opt.MaxOut = 60000
	}
	return &tool{root: root, abs: abs, opt: opt}, nil
}

type tool struct {
	root *os.Root
	abs  string
	opt  Options
}

func (t *tool) handle(ctx context.Context, raw json.RawMessage) (string, error) {
	var a struct {
		Symbol string `json:"symbol"`
		Dir    string `json:"dir"`
	}
	if err := json.Unmarshal(raw, &a); err != nil {
		return "", fmt.Errorf("bad arguments: %v", err)
	}
	return t.Doc(ctx, a.Symbol, a.Dir)
}

// Doc is the tool without the JSON around it. A failure is an ordinary error: the server reports it as a
// tool result with isError set, which the model can read and act on.
func (t *tool) Doc(ctx context.Context, symbol, dir string) (string, error) {
	if !symbolRE.MatchString(symbol) || len(symbol) > 200 || hasDotDot(symbol) {
		return "", fmt.Errorf("%q is not something go doc can look up: use a package path like net/http, optionally followed by .Symbol or .Type.Method", symbol)
	}
	if dir == "" {
		dir = "."
	}
	info, err := t.root.Stat(dir) // refuses "..", absolute paths and symlinks that lead out
	if err != nil {
		return "", fmt.Errorf("dir %q is not available: it must be a folder inside the allowed root", dir)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("dir %q is not a folder", dir)
	}

	ctx, cancel := context.WithTimeout(ctx, t.opt.Timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, t.opt.GoBin, "doc", "--", symbol)
	cmd.Dir = filepath.Join(t.abs, dir)
	cmd.Env = tools.Scrub(os.Environ())
	// A process group of its own, because go doc is a front for other processes, and killing only the first
	// leaves the rest holding the output pipe open: Wait would then never return.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = time.Second
	// stdout is the documentation; stderr is the go command talking about itself ("go: downloading ...",
	// "go: module lookup disabled"). The model gets the first when it worked and the second when it did not.
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err = cmd.Run()
	out := stdout.String()
	if err != nil && strings.TrimSpace(stderr.String()) != "" {
		out = stderr.String() + stdout.String()
	}
	text := strings.TrimSpace(agent.Clip(out, t.opt.MaxOut))
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return "", fmt.Errorf("go doc took longer than %s and was stopped", t.opt.Timeout)
	case ctx.Err() != nil:
		return "", ctx.Err()
	case err != nil:
		if text == "" {
			text = err.Error()
		}
		return "", errors.New(text) // typically: doc: no symbol Foo in package net/http
	}
	return text, nil
}

func hasDotDot(s string) bool {
	for _, part := range strings.Split(s, "/") {
		if part == ".." {
			return true
		}
	}
	return false
}
