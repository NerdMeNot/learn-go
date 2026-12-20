package main

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
)

func main() {
	p := filepath.Join("data", "2026", "..", "notes.txt") // joins and cleans
	fmt.Println(p)
	full := "/home/ana/docs/report.final.pdf"
	fmt.Println(filepath.Dir(full), filepath.Base(full), filepath.Ext(full))
	rel, _ := filepath.Rel("/home/ana", full)
	fmt.Println(rel)
	fmt.Printf("separator %q, list separator %q\n", filepath.Separator, filepath.ListSeparator)

	fmt.Println(path.Join("/api/users", "42", "posts")) // URL paths: always "/"

	for _, f := range []string{"site/index.md", "site/posts/a.md", "site/posts/b.md", "site/posts/c.txt"} {
		_ = os.MkdirAll(filepath.Dir(f), 0o755)
		_ = os.WriteFile(f, []byte("x"), 0o644)
	}
	_ = filepath.WalkDir("site", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		fmt.Println("walk:", p, d.IsDir())
		return nil
	})
	md, _ := filepath.Glob("site/posts/*.md")
	fmt.Println("glob:", md)
}
