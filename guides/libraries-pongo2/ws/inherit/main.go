package main

import (
	"embed"
	"fmt"
	"io/fs"
	"log"

	"github.com/flosch/pongo2/v8"
)

//go:embed templates
var files embed.FS

type Post struct {
	Title      string
	Paragraphs []string
}

func main() {
	root, err := fs.Sub(files, "templates")
	if err != nil {
		log.Fatal(err)
	}
	set := pongo2.NewSet("site", pongo2.NewFSLoader(root))

	tpl, err := set.FromFile("post.html")
	if err != nil {
		log.Fatal(err)
	}
	out, err := tpl.Execute(pongo2.Context{
		"post": Post{
			Title:      "Why the build is red",
			Paragraphs: []string{"It's always the cache.", "Except when it's DNS."},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print(out)
}
