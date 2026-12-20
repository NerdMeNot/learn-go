package main

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"text/tabwriter"

	"github.com/gabriel-vasile/mimetype"

	"example.com/mimetype/pics"
)

func main() {
	// Five files whose names say one thing and whose bytes say another.
	files := []struct {
		name string
		data []byte
	}{
		{"holiday.jpg", pics.PNG()},
		{"logo.png", pics.GIF()},
		{"selfie.jpeg", pics.JPEG()},
		{"IMG_0042.jpg", pics.HEICStart()},
		{"banner.webp", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"/>`)},
	}

	dir, err := os.MkdirTemp("", "uploads")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)

	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "NAME\tNET/HTTP SAYS\tMIMETYPE SAYS\tEXTENSION")
	for _, f := range files {
		path := filepath.Join(dir, f.name)
		if err := os.WriteFile(path, f.data, 0o644); err != nil {
			panic(err)
		}
		mt, err := mimetype.DetectFile(path)
		if err != nil {
			panic(err)
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", f.name, http.DetectContentType(f.data), mt, mt.Extension())
	}
	tw.Flush()
}
