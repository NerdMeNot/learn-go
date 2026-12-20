// The blank import of net/http/pprof registers its handlers on http.DefaultServeMux.
// A public server that serves DefaultServeMux serves them too.
package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	_ "net/http/pprof"
	"strings"
)

func main() {
	http.HandleFunc("GET /books/{id}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "book %s\n", r.PathValue("id"))
	})
	public := httptest.NewServer(http.DefaultServeMux) // as http.ListenAndServe(":8080", nil) does
	defer public.Close()

	for _, path := range []string{"/books/1", "/debug/pprof/", "/debug/pprof/cmdline"} {
		res, err := http.Get(public.URL + path)
		if err != nil {
			panic(err)
		}
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		first, _, _ := strings.Cut(string(body), "\n")
		if strings.Contains(first, "<") {
			first = fmt.Sprintf("(HTML, %d bytes)", len(body))
		}
		fmt.Printf("GET %-22s %d  %q\n", path, res.StatusCode, first)
	}
}
