package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/afero"
)

func main() {
	// /tmp/jail/public is what we want to share.
	// /tmp/jail/secret.txt is what we don't.
	base := "/tmp/jail"
	public := filepath.Join(base, "public")
	os.RemoveAll(base)
	must(os.MkdirAll(public, 0o755))
	must(os.WriteFile(filepath.Join(base, "secret.txt"), []byte("the password is hunter2\n"), 0o644))
	must(os.WriteFile(filepath.Join(public, "hello.txt"), []byte("hello\n"), 0o644))
	// A link inside the public folder that points out of it.
	must(os.Symlink("../secret.txt", filepath.Join(public, "link.txt")))

	jail := afero.NewBasePathFs(afero.NewOsFs(), public)

	for _, name := range []string{"hello.txt", "../secret.txt", "link.txt", "missing.txt"} {
		data, err := afero.ReadFile(jail, name)
		fmt.Printf("%-14s %q %v\n", name, data, err)
	}

	// The standard library's os.Root checks where a link leads.
	fmt.Println()
	root, err := os.OpenRoot(public)
	must(err)
	defer root.Close()
	for _, name := range []string{"hello.txt", "link.txt"} {
		data, err := root.ReadFile(name)
		fmt.Printf("os.Root %-10s %q %v\n", name, data, err)
	}
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
