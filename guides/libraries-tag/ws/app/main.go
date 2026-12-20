package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"

	"github.com/dhowden/tag"
)

func main() {
	files, err := filepath.Glob(filepath.Join(os.Args[1], "sample.*"))
	if err != nil {
		fmt.Println(err)
		return
	}
	sort.Strings(files)
	for _, path := range files {
		describe(path)
	}
}

func describe(path string) {
	name := filepath.Base(path)
	f, err := os.Open(path)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer f.Close()

	format, fileType, _ := tag.Identify(f)
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		fmt.Println(err)
		return
	}

	m, err := tag.ReadFrom(f)
	if err != nil {
		fmt.Printf("%-20s error: %v\n", name, err)
		return
	}
	n, of := m.Track()
	fmt.Printf("%-20s %-8s %-4s %q by %q, %q, %d, track %d of %d\n",
		name, m.Format(), m.FileType(), m.Title(), m.Artist(), m.Genre(), m.Year(), n, of)
	if p := m.Picture(); p != nil {
		fmt.Printf("%-20s artwork: %s, %d bytes\n", "", p.MIMEType, len(p.Data))
	}
	if fileType != "" && m.FileType() != fileType {
		fmt.Printf("%-20s FileType() says %q, tag.Identify says %q (%s)\n", "", m.FileType(), fileType, format)
	}
}
