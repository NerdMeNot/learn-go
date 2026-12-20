// rawstream is not part of gohelp. It sends one streaming request and prints the reply exactly as
// the server sends it, so you can see what is on the wire before any parser touches it.
package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"

	"gohelp/internal/claude"
)

const body = `{"model":"claude-sonnet-5-5","max_tokens":1024,"stream":true,
"messages":[{"role":"user","content":[{"type":"text","text":"what is a goroutine?"}]}]}`

func main() {
	req, err := http.NewRequest("POST", os.Getenv("ANTHROPIC_BASE_URL")+"/v1/messages", strings.NewReader(body))
	if err != nil {
		log.Fatal(err)
	}
	req.Header.Set("content-type", "application/json")
	req.Header.Set("anthropic-version", claude.Version)
	req.Header.Set("authorization", "Bearer "+os.Getenv("ANTHROPIC_API_KEY"))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	fmt.Println(resp.Status)
	fmt.Println(resp.Header.Get("content-type"))
	fmt.Println()
	io.Copy(os.Stdout, resp.Body)
}
