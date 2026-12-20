// Package godoc, first draft plus one debugging line: fmt.Println on the way in. This file replaces
// internal/godoc/godoc.go for the "noisy" builds only.
package godoc

import (
	"context"
	"encoding/json"
	"fmt"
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
		fmt.Println("looking up", a.Q)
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
