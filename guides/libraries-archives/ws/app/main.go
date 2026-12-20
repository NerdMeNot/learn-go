package main

import (
	"context"
	"fmt"
	"io/fs"
	"os"

	"github.com/mholt/archives"
)

// list prints every file in fsys. It never finds out whether it was
// handed a folder, a zip file or a tarball.
func list(fsys fs.FS) error {
	return fs.WalkDir(fsys, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		fmt.Printf("  %-14s %2d bytes\n", name, info.Size())
		return nil
	})
}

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

	// A small folder to start from.
	check(os.MkdirAll("site/css", 0o755))
	check(os.WriteFile("site/index.html", []byte("<h1>hi</h1>\n"), 0o644))
	check(os.WriteFile("site/css/main.css", []byte("h1 { color: teal }\n"), 0o644))
	check(os.WriteFile("site/notes.txt", []byte("remember the milk\n"), 0o644))

	// "site/" with a trailing slash means: the contents, not the folder itself.
	files, err := archives.FilesFromDisk(ctx, nil, map[string]string{"site/": ""})
	check(err)

	// The same files as a zip and as a gzipped tarball.
	zipFile, err := os.Create("site.zip")
	check(err)
	check(archives.Zip{}.Archive(ctx, zipFile, files))
	check(zipFile.Close())

	tgzFile, err := os.Create("site.tar.gz")
	check(err)
	tgz := archives.CompressedArchive{Archival: archives.Tar{}, Compression: archives.Gz{}}
	check(tgz.Archive(ctx, tgzFile, files))
	check(tgzFile.Close())

	// One compressed file that is not an archive at all.
	gzFile, err := os.Create("notes.txt.gz")
	check(err)
	w, err := archives.Gz{}.OpenWriter(gzFile)
	check(err)
	_, err = w.Write([]byte("remember the milk\n"))
	check(err)
	check(w.Close())
	check(gzFile.Close())

	// Same function, four different things.
	for _, name := range []string{"site", "site.zip", "site.tar.gz"} {
		fsys, err := archives.FileSystem(ctx, name, nil)
		check(err)
		fmt.Printf("%s (%T)\n", name, fsys)
		check(list(fsys))
	}

	fsys, err := archives.FileSystem(ctx, "notes.txt.gz", nil)
	check(err)
	data, err := fs.ReadFile(fsys, ".")
	check(err)
	fmt.Printf("notes.txt.gz (%T)\n  %q\n", fsys, data)
}
