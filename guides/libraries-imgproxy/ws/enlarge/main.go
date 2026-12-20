// Command enlarge asks for a 400x200 picture to be fitted into 800x400, without and with enlarge.
package main

import (
	"bytes"
	"fmt"
	"image"
	_ "image/png"
	"io"
	"log"
	"net/http"
	"os"
)

func main() {
	base := os.Getenv("IMGPROXY_URL")
	if base == "" {
		base = "http://localhost:8080"
	}
	asks := []struct{ label, path string }{
		{"rs:fit:800:400", "/insecure/rs:fit:800:400/plain/local:///photo.png@png"},
		{"rs:fit:800:400:1", "/insecure/rs:fit:800:400:1/plain/local:///photo.png@png"},
		{"rs:fit:800:400/el:1", "/insecure/rs:fit:800:400/el:1/plain/local:///photo.png@png"},
	}
	fmt.Println("the original is 400x200")
	for _, a := range asks {
		resp, err := http.Get(base + a.path)
		if err != nil {
			log.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		cfg, _, err := image.DecodeConfig(bytes.NewReader(body))
		if err != nil {
			log.Fatalf("%s: %v (status %d)", a.label, err, resp.StatusCode)
		}
		fmt.Printf("%-22s -> %dx%d\n", a.label, cfg.Width, cfg.Height)
	}
}
