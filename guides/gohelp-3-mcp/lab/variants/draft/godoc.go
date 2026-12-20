// Package godoc, first draft: the go_doc tool as a quick afternoon produces it. It works. It is also
// wrong in five ways, and the page walks through them. This file replaces internal/godoc/godoc.go
// for the "draft" build only.
package godoc

import (
	"context"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"time"

	"gohelp/internal/mcp"
)

// Options is only here so that cmd/godoc-mcp compiles unchanged.
type Options struct {
	Timeout time.Duration
	GoBin   string
	MaxOut  int
}

func Tool(rootPath string, _ Options) (mcp.ToolSpec, func() error, error) {
	handler := func(ctx context.Context, raw json.RawMessage) (string, error) {
		var a struct {
			Q string `json:"q"`
			D string `json:"d"`
		}
		if err := json.Unmarshal(raw, &a); err != nil {
			return "", err
		}
		cmd := exec.Command("go", "doc", a.Q)
		cmd.Dir = filepath.Join(rootPath, a.D)
		out, err := cmd.CombinedOutput()
		if err != nil {
			return "", err
		}
		return string(out), nil
	}
	return mcp.ToolSpec{
		Name:        "doc",
		Description: "docs",
		InputSchema: json.RawMessage(`{"type":"object","properties":{"q":{"type":"string"},"d":{"type":"string"}}}`),
		Handler:     handler,
	}, func() error { return nil }, nil
}
