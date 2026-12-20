package main

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"log/slog"
	"os"

	"github.com/evanoberholster/imagemeta"
	"github.com/evanoberholster/imagemeta/meta/logging"
)

func check(path string) {
	f, err := os.Open(path)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer f.Close()

	ex, err := imagemeta.Decode(f)
	date := "none"
	if !ex.SelectedDate().IsZero() {
		date = ex.SelectedDate().Format("2006-01-02")
	}
	fmt.Printf("%-14s error: %v, make: %q, date: %s\n", path, err, ex.IFD0.Make, date)
}

func main() {
	// A JPEG with no EXIF at all.
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, image.NewGray(image.Rect(0, 0, 16, 8)), nil); err != nil {
		fmt.Println(err)
		return
	}
	if err := os.WriteFile("plain.jpg", buf.Bytes(), 0o644); err != nil {
		fmt.Println(err)
		return
	}

	check("plain.jpg")
	check("lightroom.jpg")

	// The library does log what it skips, but only if you ask.
	logging.SetLogger(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelWarn,
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			switch a.Key {
			case slog.LevelKey, slog.MessageKey, "tagName":
				return a
			}
			return slog.Attr{}
		},
	})))
	fmt.Println()
	fmt.Println("lightroom.jpg again, with the library's warnings switched on:")
	check("lightroom.jpg")
}
