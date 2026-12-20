// Command bomb asks imgproxy to shrink a 100-megapixel picture.
package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
)

func main() {
	base := os.Getenv("IMGPROXY_URL")
	if base == "" {
		base = "http://localhost:8080"
	}
	info, err := os.Stat("images/bomb.png")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("bomb.png is 10000x10000 pixels and %d bytes on disk\n", info.Size())

	resp, err := http.Get(base + "/insecure/rs:fit:100:100/plain/local:///bomb.png@png")
	if err != nil {
		log.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Printf("status %d, %s\n", resp.StatusCode, strings.TrimSpace(string(body)))
}
