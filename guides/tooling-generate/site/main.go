// Command site embeds files three ways and lists what each pattern really took.
package main

import (
	"embed"
	"fmt"
	"io/fs"
	"strings"
)

//go:embed version.txt
var version string

//go:embed static/index.html
var index []byte

//go:embed static
var static embed.FS

//go:embed static/*
var starred embed.FS

//go:embed all:static
var everything embed.FS

// files lists every file in f, the way a file server would see them.
func files(f fs.FS) string {
	var names []string
	fs.WalkDir(f, ".", func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			names = append(names, path)
		}
		return nil
	})
	return strings.Join(names, " ")
}

func main() {
	fmt.Printf("version = %q\n", version)
	fmt.Printf("index  = %d bytes\n", len(index))
	fmt.Println("static     :", files(static))
	fmt.Println("static/*   :", files(starred))
	fmt.Println("all:static :", files(everything))

	// The paths keep the directory they were embedded from.
	if _, err := static.ReadFile("index.html"); err != nil {
		fmt.Println("ReadFile(index.html):", err)
	}
	root, _ := fs.Sub(static, "static")
	page, _ := fs.ReadFile(root, "index.html")
	fmt.Printf("fs.Sub then index.html: %s", page)
}
