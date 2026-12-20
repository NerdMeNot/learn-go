// Command loopback serves a picture from 127.0.0.1 and asks imgproxy to fetch it from there.
package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
)

func main() {
	base := os.Getenv("IMGPROXY_URL")
	if base == "" {
		base = "http://localhost:8080"
	}

	ln, err := net.Listen("tcp", "127.0.0.1:9191")
	if err != nil {
		log.Fatal(err)
	}
	go http.Serve(ln, http.FileServer(http.Dir("images")))

	// Prove the picture really is there before blaming imgproxy.
	direct, err := http.Get("http://127.0.0.1:9191/photo.png")
	if err != nil {
		log.Fatal(err)
	}
	direct.Body.Close()
	fmt.Println("straight from the file server:", direct.Status)

	resp, err := http.Get(base + "/insecure/rs:fit:200:100/plain/http://127.0.0.1:9191/photo.png@png")
	if err != nil {
		log.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Printf("through imgproxy: status %d, %s, %d bytes\n",
		resp.StatusCode, resp.Header.Get("Content-Type"), len(body))
	if resp.StatusCode != http.StatusOK {
		fmt.Println("body:", strings.TrimSpace(string(body)))
	}
}
