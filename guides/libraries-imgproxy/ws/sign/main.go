// Command sign asks imgproxy for the same resize with three different "signatures".
package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
)

// The pair from imgproxy's "Signing a URL" page: key "secret" and salt "hello", hex-encoded.
// Good enough for a demo, much too weak for a real server.
const (
	keyHex  = "736563726574"
	saltHex = "68656C6C6F"
)

func sign(path string) string {
	key, _ := hex.DecodeString(keyHex)
	salt, _ := hex.DecodeString(saltHex)
	mac := hmac.New(sha256.New, key)
	mac.Write(salt)
	mac.Write([]byte(path))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func main() {
	base := os.Getenv("IMGPROXY_URL")
	if base == "" {
		base = "http://localhost:8080"
	}
	rest := "/rs:fit:200:100/plain/local:///photo.png@png"

	for _, sig := range []string{"insecure", "whatever", sign(rest)} {
		resp, err := http.Get(base + "/" + sig + rest)
		if err != nil {
			log.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		shown := fmt.Sprintf("%d bytes of %s", len(body), resp.Header.Get("Content-Type"))
		if resp.StatusCode != http.StatusOK {
			shown = strings.TrimSpace(string(body))
		}
		fmt.Printf("%-44s -> %d %s\n", sig, resp.StatusCode, shown)
	}
}
