// godoc-mcp on mark3labs/mcp-go: the same go_doc tool as the official-SDK version.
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
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

var symbolRE = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_./-]*$`)

var root *os.Root
var abs string

func goDoc(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	symbol, err := req.RequireString("symbol")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	if !symbolRE.MatchString(symbol) {
		return mcp.NewToolResultError(fmt.Sprintf("symbol %q does not look like a Go package or symbol, for example net/http.Client.Do", symbol)), nil
	}
	dir := req.GetString("dir", ".")
	if info, err := root.Stat(dir); err != nil || !info.IsDir() {
		return mcp.NewToolResultError(fmt.Sprintf("dir %q is not a folder inside the allowed root", dir)), nil
	}

	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "doc", "--", symbol)
	cmd.Dir = filepath.Join(abs, dir)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("go doc failed:\n%s", out)), nil
	}
	return mcp.NewToolResultText(string(out)), nil
}

func main() {
	rootDir := flag.String("root", ".", "the only folder the tool may look in")
	flag.Parse()
	log.SetFlags(0)

	var err error
	if abs, err = filepath.Abs(*rootDir); err != nil {
		log.Fatal(err)
	}
	if root, err = os.OpenRoot(abs); err != nil {
		log.Fatal(err)
	}

	s := server.NewMCPServer("godoc", "v0.1.0", server.WithToolCapabilities(false))
	s.AddTool(mcp.NewTool("go_doc",
		mcp.WithDescription("Show the documentation of a Go package, type, function or method, "+
			"exactly as `go doc` prints it, from the real source. Use this instead of "+
			"remembering an API. Read-only."),
		mcp.WithString("symbol", mcp.Required(),
			mcp.Description("What to look up: a package (net/http), a package and a symbol (net/http.Client), or a method (net/http.Client.Do). Standard library or a package of the module in dir.")),
		mcp.WithString("dir",
			mcp.Description("Folder of the Go module to look up in, relative to the allowed root. Only needed for packages that are not in the standard library. Defaults to the root.")),
	), goDoc)

	log.Printf("godoc-mcp serving %s", abs)
	if err := server.ServeStdio(s); err != nil {
		log.Printf("server stopped: %v", err)
	}
}
