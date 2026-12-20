package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"sort"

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

	// A real .tar.gz, held in memory.
	check(os.WriteFile("hello.txt", []byte("hello\n"), 0o644))
	files, err := archives.FilesFromDisk(ctx, nil, map[string]string{"hello.txt": ""})
	check(err)
	var buf bytes.Buffer
	tgz := archives.CompressedArchive{Archival: archives.Tar{}, Compression: archives.Gz{}}
	check(tgz.Archive(ctx, &buf, files))
	data := buf.Bytes()

	// Ask what it is, 100 times, under three different names.
	for _, name := range []string{"photos.tar.gz", "", "photos.zip"} {
		seen := map[string]int{}
		var wrong archives.Format
		for range 100 {
			format, _, err := archives.Identify(ctx, name, bytes.NewReader(data))
			check(err)
			ext := format.Extension()
			seen[ext]++
			if ext == ".zip.gz" {
				wrong = format
			}
		}
		var exts []string
		for ext := range seen {
			exts = append(exts, ext)
		}
		sort.Strings(exts)
		fmt.Printf("name %q:\n", name)
		for _, ext := range exts {
			fmt.Printf("  %-8s %3d of 100\n", ext, seen[ext])
		}

		// What happens if you believe the wrong answer.
		if ex, ok := wrong.(archives.Extractor); ok {
			err := ex.Extract(ctx, bytes.NewReader(data), func(context.Context, archives.FileInfo) error { return nil })
			fmt.Println("  extracting as .zip.gz:", err)
		}
	}
}
