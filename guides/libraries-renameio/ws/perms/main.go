package main

import (
	"fmt"
	"os"
	"path/filepath"

	renameio1 "github.com/google/renameio"
	renameio2 "github.com/google/renameio/v2"
)

func main() {
	dir, err := os.MkdirTemp("", "perms")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)

	writers := []struct {
		name string
		fn   func(string, []byte, os.FileMode) error
	}{
		{"os.WriteFile", os.WriteFile},
		{"renameio v1.0.1", func(p string, d []byte, m os.FileMode) error { return renameio1.WriteFile(p, d, m) }},
		{"renameio/v2 v2.0.2", func(p string, d []byte, m os.FileMode) error { return renameio2.WriteFile(p, d, m) }},
	}

	fmt.Printf("%-20s %-22s %s\n", "", "new file, asked 0666", "file that was 0600, asked 0644")
	for i, w := range writers {
		fresh := filepath.Join(dir, fmt.Sprint("fresh", i))
		if err := w.fn(fresh, []byte("x"), 0o666); err != nil {
			panic(err)
		}
		old := filepath.Join(dir, fmt.Sprint("old", i))
		os.WriteFile(old, []byte("x"), 0o600)
		if err := w.fn(old, []byte("y"), 0o644); err != nil {
			panic(err)
		}
		a, _ := os.Stat(fresh)
		b, _ := os.Stat(old)
		fmt.Printf("%-20s %-22v %v\n", w.name, a.Mode().Perm(), b.Mode().Perm())
	}
}
