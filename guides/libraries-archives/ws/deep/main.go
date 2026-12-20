package main

import (
	"context"
	"fmt"
	"io/fs"
	"os"

	"github.com/mholt/archives"
)

func check(err error) {
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
}

func main() {
	ctx := context.Background()
	tmp, err := os.MkdirTemp("", "archives")
	check(err)
	defer os.RemoveAll(tmp)
	check(os.Chdir(tmp))

	// A folder with a loose file and a zip file in it.
	check(os.MkdirAll("photos/inside", 0o755))
	check(os.WriteFile("photos/cat.txt", []byte("meow\n"), 0o644))
	check(os.WriteFile("photos/inside/dog.txt", []byte("woof\n"), 0o644))

	files, err := archives.FilesFromDisk(ctx, nil, map[string]string{"photos/inside/": ""})
	check(err)
	check(os.MkdirAll("shelf", 0o755))
	check(os.WriteFile("shelf/readme.txt", []byte("hello\n"), 0o644))
	zipFile, err := os.Create("shelf/photos.zip")
	check(err)
	check(archives.Zip{}.Archive(ctx, zipFile, files))
	check(zipFile.Close())

	// Walk the folder as if photos.zip were a folder too.
	root, err := os.Getwd()
	check(err)
	fsys := &archives.DeepFS{Root: root + "/shelf"}
	err = fs.WalkDir(fsys, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			fmt.Println(name)
		}
		return nil
	})
	check(err)

	// And read from inside the zip by that path.
	data, err := fs.ReadFile(fsys, "photos.zip/dog.txt")
	fmt.Printf("photos.zip/dog.txt: %q, err: %v\n", data, err)
}
