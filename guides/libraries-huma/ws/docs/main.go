// What a Huma API serves besides your own routes. Nothing here is registered by hand.
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
)

func main() {
	mux := http.NewServeMux()
	humago.New(mux, huma.DefaultConfig("Bookshelf", "1.0.0"))

	for _, path := range []string{"/docs", "/openapi.json", "/openapi.yaml", "/openapi-3.0.json"} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		fmt.Printf("GET %-17s %d %s\n", path, rec.Code, rec.Header().Get("Content-Type"))

		if path == "/docs" {
			for _, line := range strings.Split(rec.Body.String(), "\n") {
				if _, rest, ok := strings.Cut(line, `<script src="`); ok {
					src, _, _ := strings.Cut(rest, `"`)
					fmt.Println("  page loads its viewer from " + src)
				}
			}
		}
	}
}
