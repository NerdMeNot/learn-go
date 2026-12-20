// pprof on a mux of its own, served apart from the public one: the public server has no
// /debug/pprof/, and the debug server (in production, bound to localhost or an internal
// port) has all of it.
package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/pprof"
	"os"
	"strings"
)

func debugMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /debug/pprof/", pprof.Index) // also serves heap, goroutine, allocs, ...
	mux.HandleFunc("GET /debug/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("GET /debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("GET /debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("GET /debug/pprof/trace", pprof.Trace)
	return mux
}

func get(url string) (int, []byte) {
	res, err := http.Get(url)
	if err != nil {
		panic(err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	return res.StatusCode, body
}

var keep [][]byte

func main() {
	app := http.NewServeMux()
	app.HandleFunc("GET /books/{id}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "book %s\n", r.PathValue("id"))
	})
	public := httptest.NewServer(app)
	defer public.Close()
	debug := httptest.NewServer(debugMux())
	defer debug.Close()

	code, _ := get(public.URL + "/debug/pprof/")
	fmt.Println("public /debug/pprof/:", code)
	code, _ = get(debug.URL + "/debug/pprof/")
	fmt.Println("debug  /debug/pprof/:", code)

	// Some work worth profiling: 2,000 allocations of 64 KiB, kept alive.
	for range 2000 {
		keep = append(keep, make([]byte, 64<<10))
	}

	// debug=1 is the text form; the first line of the goroutine profile is its total.
	_, body := get(debug.URL + "/debug/pprof/goroutine?debug=1")
	first, _, _ := strings.Cut(string(body), "\n")
	fmt.Println("goroutine?debug=1:", first)

	// debug=0 (the default) is the binary profile that `go tool pprof` reads.
	_, body = get(debug.URL + "/debug/pprof/heap?gc=1")
	if err := os.WriteFile("heap.pb.gz", body, 0o644); err != nil {
		panic(err)
	}
	fmt.Println("wrote heap.pb.gz:", len(body) > 0)
}
