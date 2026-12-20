// Command app asks a running imgproxy for the same picture four ways.
package main

import (
	"bytes"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"log"
	"net/http"
	"os"

	_ "golang.org/x/image/webp"
)

func main() {
	base := os.Getenv("IMGPROXY_URL")
	if base == "" {
		base = "http://localhost:8080"
	}

	f, err := os.Open("images/photo.png")
	if err != nil {
		log.Fatal(err)
	}
	cfg, format, err := image.DecodeConfig(f)
	f.Close()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%-26s %s %dx%d\n", "the original, on disk", format, cfg.Width, cfg.Height)

	asks := []struct{ label, path string }{
		{"fit 200x100, as jpg", "/insecure/rs:fit:200:100/plain/local:///photo.png@jpg"},
		{"fit 200x100, as webp", "/insecure/rs:fit:200:100/plain/local:///photo.png@webp"},
		{"fill 100x100, as png", "/insecure/rs:fill:100:100/plain/local:///photo.png@png"},
		{"fit 200x100, no format", "/insecure/rs:fit:200:100/plain/local:///photo.png"},
	}
	for _, a := range asks {
		resp, err := http.Get(base + a.path)
		if err != nil {
			log.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		cfg, format, err := image.DecodeConfig(bytes.NewReader(body))
		if err != nil {
			log.Fatalf("%s: %v (status %d)", a.label, err, resp.StatusCode)
		}
		fmt.Printf("%-26s %s %dx%d, %d bytes (Content-Type %s)\n",
			a.label, format, cfg.Width, cfg.Height, len(body), resp.Header.Get("Content-Type"))
	}
}
