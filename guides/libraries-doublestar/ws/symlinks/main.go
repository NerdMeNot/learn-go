// A folder with a link that points at its own parent, globbed with **/*.txt.
package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
)

func main() {
	root := filepath.Join(os.TempDir(), "loop")
	os.RemoveAll(root)
	defer os.RemoveAll(root)

	// project/notes.txt, and project/again -> . (a link back to the folder it is in)
	project := filepath.Join(root, "project")
	if err := os.MkdirAll(project, 0o755); err != nil {
		panic(err)
	}
	if err := os.WriteFile(filepath.Join(project, "notes.txt"), []byte("hi"), 0o644); err != nil {
		panic(err)
	}
	if err := os.Symlink(".", filepath.Join(project, "again")); err != nil {
		panic(err)
	}
	fsys := os.DirFS(project)

	// The standard library walks without following links.
	var std []string
	fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && filepath.Ext(p) == ".txt" {
			std = append(std, p)
		}
		return nil
	})
	fmt.Println("fs.WalkDir finds", len(std), "file:", std)

	m, err := doublestar.Glob(fsys, "**/*.txt")
	fmt.Println("doublestar finds", len(m), "files, error:", err)
	fmt.Println("  first:", m[0])
	fmt.Println("  second:", m[1])
	last := m[len(m)-1]
	fmt.Println("  last: again/ repeated", strings.Count(last, "again/"), "times, then notes.txt")

	_, err = doublestar.Glob(fsys, "**/*.txt", doublestar.WithFailOnIOErrors())
	msg := err.Error()
	fmt.Println("with WithFailOnIOErrors(), the error ends:", msg[strings.LastIndex(msg, ": ")+2:])

	m, err = doublestar.Glob(fsys, "**/*.txt", doublestar.WithNoFollow())
	fmt.Println("with WithNoFollow() finds", len(m), "file:", m, "error:", err)
}
