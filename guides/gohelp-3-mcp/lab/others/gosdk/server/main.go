// godoc-mcp: one MCP tool, go_doc, that runs `go doc` for an assistant.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"syscall"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// A package path, optionally followed by .Symbol and .Method. No spaces, no leading dash.
var symbolRE = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_./-]*$`)

type docArgs struct {
	Symbol string `json:"symbol" jsonschema:"What to look up: a package (net/http), a package and a symbol (net/http.Client), or a method (net/http.Client.Do). Standard library or a package of the module in dir."`
	Dir    string `json:"dir,omitempty" jsonschema:"Folder of the Go module to look up in, relative to the allowed root. Only needed for packages that are not in the standard library. Defaults to the root."`
}

type docServer struct {
	root *os.Root
	abs  string
}

func (s *docServer) goDoc(ctx context.Context, req *mcp.CallToolRequest, in docArgs) (*mcp.CallToolResult, any, error) {
	if !symbolRE.MatchString(in.Symbol) {
		return failure("symbol %q does not look like a Go package or symbol, for example net/http.Client.Do", in.Symbol), nil, nil
	}
	dir := in.Dir
	if dir == "" {
		dir = "."
	}
	// os.Root refuses ".." and symlinks that lead out of the root.
	if info, err := s.root.Stat(dir); err != nil || !info.IsDir() {
		return failure("dir %q is not a folder inside the allowed root", in.Dir), nil, nil
	}

	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "doc", "--", in.Symbol)
	cmd.Dir = filepath.Join(s.abs, dir)
	// go doc starts helpers of its own. Put them all in one process group and, when the
	// context ends, kill the group. WaitDelay stops us waiting on a pipe something kept open.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = time.Second
	out, err := cmd.CombinedOutput()
	if err != nil {
		if ctx.Err() != nil {
			log.Printf("go doc %s stopped: %v", in.Symbol, ctx.Err())
			return failure("go doc was cancelled or timed out: %v", ctx.Err()), nil, nil
		}
		return failure("go doc failed:\n%s", out), nil, nil
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(out)}}}, nil, nil
}

// failure is a tool error: the call worked, the tool says no. The assistant sees the text.
func failure(format string, a ...any) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		IsError: true,
		Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf(format, a...)}},
	}
}

func newServer(rootDir string) (*mcp.Server, error) {
	abs, err := filepath.Abs(rootDir)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(abs)
	if err != nil {
		return nil, err
	}
	s := &docServer{root: root, abs: abs}

	server := mcp.NewServer(&mcp.Implementation{Name: "godoc", Version: "v0.1.0"}, nil)
	mcp.AddTool(server, &mcp.Tool{
		Name: "go_doc",
		Description: "Shows the documentation of a Go package, type, function or method, exactly as " +
			"the `go doc` command prints it from the real source: signatures and doc comments. " +
			"Use it before writing code that calls a Go API, instead of relying on memory of what " +
			"the API looks like. It works for the standard library and for packages of the module " +
			"in `dir`. It only reads documentation: it does not build, run or change anything, " +
			"and it does not print function bodies.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, s.goDoc)
	return server, nil
}

func main() {
	rootDir := flag.String("root", ".", "the only folder the tool may look in")
	flag.Parse()
	log.SetFlags(0)

	server, err := newServer(*rootDir)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("godoc-mcp serving %s", *rootDir) // log writes to stderr, never stdout
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Printf("server stopped: %v", err)
	}
}
