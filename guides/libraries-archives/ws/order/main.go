package main

import (
	"bytes"
	"context"
	"crypto/sha256"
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

// build makes a tarball from files and returns its checksum and the
// order of the names inside it.
func build(ctx context.Context, files []archives.FileInfo) (string, string) {
	var buf bytes.Buffer
	check(archives.Tar{}.Archive(ctx, &buf, files))
	var order string
	for _, f := range files {
		order += f.NameInArchive + " "
	}
	return fmt.Sprintf("%x", sha256.Sum256(buf.Bytes()))[:12], order
}

func main() {
	ctx := context.Background()
	tmp, err := os.MkdirTemp("", "archives")
	check(err)
	defer os.RemoveAll(tmp)
	check(os.Chdir(tmp))

	names := []string{"a.txt", "b.txt", "c.txt"}
	for _, n := range names {
		check(os.WriteFile(n, []byte("same content, every time\n"), 0o644))
	}
	opts := &archives.FromDiskOptions{ClearAttributes: true} // no timestamps either

	// One call, three entries in the map.
	sums := map[string]string{}
	for range 100 {
		files, err := archives.FilesFromDisk(ctx, opts, map[string]string{"a.txt": "", "b.txt": "", "c.txt": ""})
		check(err)
		sum, order := build(ctx, files)
		sums[sum] = order
	}
	fmt.Println("one FilesFromDisk call with a map of three files, built 100 times:")
	report(sums)

	// One call per file, in an order we choose.
	sums = map[string]string{}
	for range 100 {
		var files []archives.FileInfo
		for _, n := range names {
			more, err := archives.FilesFromDisk(ctx, opts, map[string]string{n: ""})
			check(err)
			files = append(files, more...)
		}
		sum, order := build(ctx, files)
		sums[sum] = order
	}
	fmt.Println("one call per file, in a fixed order, built 100 times:")
	report(sums)
}

func report(sums map[string]string) {
	var orders []string
	for sum, order := range sums {
		orders = append(orders, order+" "+sum)
	}
	sort.Strings(orders)
	fmt.Printf("  %d different archives\n", len(sums))
	for _, o := range orders {
		fmt.Println("  ", o)
	}
}
