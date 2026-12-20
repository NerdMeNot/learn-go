// Finding files with ** in a project tree: what io/fs.Glob does with it, what doublestar
// does, and what a pattern like internal/** includes.
package main

import (
	"fmt"
	"io/fs"
	"path"
	"testing/fstest"

	"github.com/bmatcuk/doublestar/v4"
)

func main() {
	// A small project, held in memory so the output never depends on a disk.
	project := fstest.MapFS{
		"main.go":                        {Data: []byte("package main")},
		"README.md":                      {Data: []byte("# demo")},
		"cmd/app/main.go":                {Data: []byte("package main")},
		"internal/store/store.go":        {Data: []byte("package store")},
		"internal/store/store_test.go":   {Data: []byte("package store")},
		"internal/store/testdata/a.json": {Data: []byte("{}")},
		"docs/guide.md":                  {Data: []byte("# guide")},
	}

	show := func(label string, matches []string, err error) {
		fmt.Printf("%-34s %v", label, matches)
		if err != nil {
			fmt.Printf(" error: %v", err)
		}
		fmt.Println()
	}

	fmt.Println("Every .go file, at any depth")
	m, err := fs.Glob(project, "**/*.go")
	show("io/fs  **/*.go", m, err)
	m, err = doublestar.Glob(project, "**/*.go")
	show("doublestar  **/*.go", m, err)

	fmt.Println()
	fmt.Println("Go files and Markdown files in one go")
	m, err = doublestar.Glob(project, "**/*.{go,md}")
	show("doublestar  **/*.{go,md}", m, err)
	std, _ := path.Match("*.{go,md}", "main.go")
	ours, _ := doublestar.Match("*.{go,md}", "main.go")
	fmt.Printf("%-34s path.Match: %v, doublestar.Match: %v\n", "does *.{go,md} match main.go?", std, ours)

	fmt.Println()
	fmt.Println("Everything under internal")
	m, err = doublestar.Glob(project, "internal/**")
	show("internal/**", m, err)
	m, err = doublestar.Glob(project, "internal/**/")
	show("internal/**/", m, err)
	m, err = doublestar.Glob(project, "internal/**", doublestar.WithFilesOnly())
	show("internal/** + WithFilesOnly()", m, err)

	ok, err := doublestar.Match("**/*_test.go", "internal/store/store_test.go")
	fmt.Println()
	fmt.Println("Match, no disk at all: **/*_test.go against internal/store/store_test.go:", ok, err)
}
