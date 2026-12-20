package main

import (
	"context"
	"fmt"
	"os"

	"github.com/mholt/archives"
)

func check(err error) {
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
}

func listTar(name string, f archives.Extractor) {
	file, err := os.Open(name)
	check(err)
	defer file.Close()
	err = f.Extract(context.Background(), file, func(ctx context.Context, info archives.FileInfo) error {
		fmt.Println("  ", info.NameInArchive)
		return nil
	})
	check(err)
}

func main() {
	ctx := context.Background()
	tmp, err := os.MkdirTemp("", "archives")
	check(err)
	defer os.RemoveAll(tmp)
	check(os.Chdir(tmp))

	check(os.WriteFile("first.txt", []byte("one\n"), 0o644))
	check(os.WriteFile("last-minute.txt", []byte("two\n"), 0o644))

	first, err := archives.FilesFromDisk(ctx, nil, map[string]string{"first.txt": ""})
	check(err)
	out, err := os.Create("box.tar")
	check(err)
	check(archives.Tar{}.Archive(ctx, out, first))
	check(out.Close())
	fmt.Println("before:")
	listTar("box.tar", archives.Tar{})

	// Append to the existing file, without writing it all again.
	late, err := archives.FilesFromDisk(ctx, nil, map[string]string{"last-minute.txt": ""})
	check(err)
	box, err := os.OpenFile("box.tar", os.O_RDWR, 0o644)
	check(err)
	check(archives.Tar{}.Insert(ctx, box, late))
	check(box.Close())
	fmt.Println("after Insert:")
	listTar("box.tar", archives.Tar{})

	// A compressed archive can't be appended to: it has no Insert method.
	var format archives.Format = archives.CompressedArchive{
		Archival: archives.Tar{}, Compression: archives.Gz{},
	}
	_, ok := format.(archives.Inserter)
	fmt.Println(".tar.gz can Insert:", ok)
	_, ok = archives.Format(archives.Tar{}).(archives.Inserter)
	fmt.Println(".tar can Insert:", ok)
}
