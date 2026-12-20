// godoc-mcp on metoro-io/mcp-golang: the same go_doc tool as the official-SDK version.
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

	mcp_golang "github.com/metoro-io/mcp-golang"
	"github.com/metoro-io/mcp-golang/transport/stdio"
)

var symbolRE = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_./-]*$`)

var root *os.Root
var abs string

type Args struct {
	Symbol string `json:"symbol" jsonschema:"required,description=What to look up: a package (net/http)\\, a package and a symbol (net/http.Client)\\, or a method (net/http.Client.Do)."`
	Dir    string `json:"dir" jsonschema:"description=Folder of the Go module to look up in\\, relative to the allowed root. Defaults to the root."`
}

func goDoc(ctx context.Context, a Args) (*mcp_golang.ToolResponse, error) {
	if !symbolRE.MatchString(a.Symbol) {
		return nil, fmt.Errorf("symbol %q does not look like a Go package or symbol", a.Symbol)
	}
	dir := a.Dir
	if dir == "" {
		dir = "."
	}
	if info, err := root.Stat(dir); err != nil || !info.IsDir() {
		return nil, fmt.Errorf("dir %q is not a folder inside the allowed root", dir)
	}
	cmd := exec.CommandContext(ctx, "go", "doc", "--", a.Symbol)
	cmd.Dir = filepath.Join(abs, dir)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("go doc failed:\n%s", out)
	}
	return mcp_golang.NewToolResponse(mcp_golang.NewTextContent(string(out))), nil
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

	server := mcp_golang.NewServer(stdio.NewStdioServerTransport())
	if err := server.RegisterTool("go_doc", "Show the documentation of a Go package, type, function or method, exactly as `go doc` prints it, from the real source. Read-only.", goDoc); err != nil {
		log.Fatal(err)
	}
	log.Printf("godoc-mcp serving %s", abs)
	if err := server.Serve(); err != nil {
		log.Fatal(err)
	}
	select {}
}
