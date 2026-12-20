package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"

	"github.com/starfederation/datastar-go/datastar"
)

// progress reports how far a deploy is. With no steps at all, done/total is 0/0.
func progress(done, total int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sse := datastar.NewSSE(w, r)
		sse.PatchElements(`<div id="status">checking</div>`)
		sse.MarshalAndPatchSignals(map[string]any{"ratio": float64(done) / float64(total)})
		sse.PatchElements(`<div id="status">finished</div>`)
	}
}

// recovering prints what the handler panicked with, so we can see it.
func recovering(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				fmt.Println("server recovered:", v)
				panic(http.ErrAbortHandler)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func get(name string, h http.Handler) {
	srv := httptest.NewServer(h)
	defer srv.Close()
	fmt.Println("---", name)
	resp, err := http.Get(srv.URL)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	fmt.Println("client status:", resp.Status)
	fmt.Print(string(body))
	fmt.Println("client read error:", err)
}

func main() {
	get("3 of 4 steps", recovering(progress(3, 4)))
	get("0 of 0 steps", recovering(progress(0, 0)))
}
