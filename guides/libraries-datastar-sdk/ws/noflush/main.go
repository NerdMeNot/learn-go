package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"

	"github.com/starfederation/datastar-go/datastar"
)

func hello(w http.ResponseWriter, r *http.Request) {
	sse := datastar.NewSSE(w, r)
	sse.PatchElements(`<div id="hello">Hello</div>`)
}

// plain is the kind of wrapper a logging or metrics middleware writes: it embeds
// the http.ResponseWriter, so it has Write and Header but not Flush.
type plain struct{ http.ResponseWriter }

// unwrapping is the same wrapper with one more method.
type unwrapping struct{ http.ResponseWriter }

func (u unwrapping) Unwrap() http.ResponseWriter { return u.ResponseWriter }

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

func try(name string, wrap func(http.ResponseWriter) http.ResponseWriter) {
	h := recovering(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hello(wrap(w), r)
	}))
	srv := httptest.NewServer(h)
	defer srv.Close()

	fmt.Println("---", name)
	resp, err := http.Get(srv.URL)
	if err != nil {
		fmt.Println("client error:", err.(*url.Error).Err)
		return
	}
	defer resp.Body.Close()
	fmt.Println("client status:", resp.Status)
}

func main() {
	try("wrapper without Unwrap", func(w http.ResponseWriter) http.ResponseWriter { return plain{w} })
	try("wrapper with Unwrap", func(w http.ResponseWriter) http.ResponseWriter { return unwrapping{w} })
}
