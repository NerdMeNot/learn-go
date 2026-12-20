package main

import (
	"fmt"
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"

	"github.com/starfederation/datastar-go/datastar"
)

// greet puts a name from the query string into a snippet of HTML.
func greet(escape func(string) string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")
		sse := datastar.NewSSE(w, r)
		sse.PatchElements(fmt.Sprintf(`<p id="greeting">Hello, %s</p>`, escape(name)))
	}
}

func get(label string, h http.HandlerFunc, name string) {
	srv := httptest.NewServer(h)
	defer srv.Close()
	resp, err := http.Get(srv.URL + "?name=" + url.QueryEscape(name))
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	fmt.Println("---", label)
	fmt.Print(string(body))
}

func main() {
	evil := `<img src=x onerror="alert(1)">`
	get("as typed", greet(func(s string) string { return s }), evil)
	get("html.EscapeString", greet(html.EscapeString), evil)
}
