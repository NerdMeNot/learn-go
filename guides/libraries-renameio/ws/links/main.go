package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/google/renameio/v2"
)

func read(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return err.Error()
	}
	return string(b)
}

func run(name string, write func(path string, data []byte, perm os.FileMode) error) {
	dir, err := os.MkdirTemp("", "links")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	target := filepath.Join(dir, "target.txt")
	link := filepath.Join(dir, "link.txt")
	twin := filepath.Join(dir, "twin.txt")

	os.WriteFile(target, []byte("v1"), 0o644)
	os.Symlink("target.txt", link)
	os.Link(target, twin)
	open, err := os.Open(target)
	if err != nil {
		panic(err)
	}
	defer open.Close()

	fmt.Println(name)

	// 1. write through the symlink
	if err := write(link, []byte("v2"), 0o644); err != nil {
		panic(err)
	}
	fi, _ := os.Lstat(link)
	fmt.Printf("  wrote v2 to link.txt\n")
	fmt.Printf("    link.txt is still a symlink: %v\n", fi.Mode()&os.ModeSymlink != 0)
	fmt.Printf("    target.txt holds:            %s\n", read(target))

	// 2. write to the file itself, which has a hard link and an open handle
	os.WriteFile(target, []byte("v1"), 0o644)
	os.Remove(link)
	open.Seek(0, io.SeekStart)
	if err := write(target, []byte("v2"), 0o644); err != nil {
		panic(err)
	}
	held, _ := io.ReadAll(open)
	fmt.Printf("  wrote v2 to target.txt\n")
	fmt.Printf("    target.txt holds:            %s\n", read(target))
	fmt.Printf("    twin.txt (hard link) holds:  %s\n", read(twin))
	fmt.Printf("    open handle reads:           %s\n\n", held)
}

func main() {
	run("os.WriteFile", os.WriteFile)
	run("renameio.WriteFile", func(path string, data []byte, perm os.FileMode) error {
		return renameio.WriteFile(path, data, perm)
	})
}
