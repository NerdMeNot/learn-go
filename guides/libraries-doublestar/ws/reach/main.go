// Patterns that quietly find nothing, or less than you meant, and the one that fixes
// the "../" and "/" kind.
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/bmatcuk/doublestar/v4"
)

func main() {
	// A real folder this time: /tmp/site/src/a.go, /tmp/site/src/deep/b.go
	root := filepath.Join(os.TempDir(), "site")
	os.RemoveAll(root)
	defer os.RemoveAll(root)
	for _, f := range []string{"src/a.go", "src/deep/b.go"} {
		p := filepath.Join(root, f)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			panic(err)
		}
		if err := os.WriteFile(p, []byte("package x"), 0o644); err != nil {
			panic(err)
		}
	}

	fsys := os.DirFS(root)
	try := func(pattern string, opts ...doublestar.GlobOption) {
		m, err := doublestar.Glob(fsys, pattern, opts...)
		fmt.Printf("%-32s -> %v, error: %v\n", fmt.Sprintf("Glob(%q)", pattern), m, err)
	}

	try("src/**/*.go")
	try("src/**.go")
	try(root + "/src/**/*.go")
	try(root+"/src/**/*.go", doublestar.WithFailOnIOErrors())
	try("src/../src/**/*.go")
	try("src/**/*.{go,md")

	// The fix for a pattern that carries its own folder: split it first.
	base, rest := doublestar.SplitPattern(root + "/src/**/*.go")
	fmt.Printf("\nSplitPattern gives base %q and pattern %q\n", base, rest)
	m, err := doublestar.Glob(os.DirFS(base), rest)
	fmt.Printf("Glob on that -> %v, error: %v\n", m, err)
}
