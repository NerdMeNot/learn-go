// **/*.go over a project that has a .git folder and a node_modules folder.
package main

import (
	"fmt"
	"io/fs"
	"testing/fstest"

	"github.com/bmatcuk/doublestar/v4"
)

func main() {
	project := fstest.MapFS{
		"main.go":                                {Data: []byte("package main")},
		"internal/app.go":                        {Data: []byte("package internal")},
		".git/hooks/pre-commit.go":               {Data: []byte("package hooks")},
		"web/node_modules/flatbuffers/gen/db.go": {Data: []byte("package gen")},
	}

	m, _ := doublestar.Glob(project, "**/*.go")
	fmt.Println("plain:        ", m)

	m, _ = doublestar.Glob(project, "**/*.go", doublestar.WithNoHidden())
	fmt.Println("WithNoHidden: ", m)

	// GlobWalk only calls back for paths that match the pattern, so it never offers
	// a folder to skip.
	var files, folders int
	err := doublestar.GlobWalk(project, "**/*.go", func(p string, d fs.DirEntry) error {
		if d.IsDir() {
			folders++
		} else {
			files++
		}
		return nil
	})
	fmt.Println("GlobWalk callbacks:", files, "files,", folders, "folders, error:", err)

	// To skip folders by name, walk the tree yourself and use the pattern for the files.
	var kept []string
	err = fs.WalkDir(project, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == ".git" || d.Name() == "node_modules") {
			return fs.SkipDir
		}
		if ok, _ := doublestar.Match("**/*.go", p); ok && !d.IsDir() {
			kept = append(kept, p)
		}
		return nil
	})
	fmt.Println("WalkDir + Match:", kept, err)
}
