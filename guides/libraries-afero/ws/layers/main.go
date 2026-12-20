package main

import (
	"archive/zip"
	"bytes"
	"fmt"

	"github.com/spf13/afero"
	"github.com/spf13/afero/zipfs"
)

func main() {
	// A "real" folder, here just another in-memory one, with one file in it.
	base := afero.NewMemMapFs()
	afero.WriteFile(base, "/etc/motd", []byte("welcome\n"), 0o644)

	// Layer 1: a read-only view of it. Writes are refused.
	ro := afero.NewReadOnlyFs(base)
	err := afero.WriteFile(ro, "/etc/motd", []byte("hacked\n"), 0o644)
	fmt.Println("read-only write:", err)

	// Layer 2: reads fall through to ro, writes land in a second filesystem.
	scratch := afero.NewMemMapFs()
	sandbox := afero.NewCopyOnWriteFs(ro, scratch)
	before, _ := afero.ReadFile(sandbox, "/etc/motd")
	err = afero.WriteFile(sandbox, "/etc/motd", []byte("edited\n"), 0o644)
	after, _ := afero.ReadFile(sandbox, "/etc/motd")
	orig, _ := afero.ReadFile(base, "/etc/motd")
	fmt.Printf("sandbox before: %q\nsandbox write:  %v\nsandbox after:  %q\nthe original:   %q\n", before, err, after, orig)

	// A zip file, built in memory, read as a folder.
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("docs/readme.md")
	w.Write([]byte("# hi\n"))
	zw.Close()
	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		fmt.Println(err)
		return
	}
	archive := zipfs.New(zr)
	data, err := afero.ReadFile(archive, "docs/readme.md")
	fmt.Printf("\nfrom the zip: %q %v\n", data, err)
}
