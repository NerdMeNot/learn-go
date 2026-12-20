// The mutex and block profiles are empty until the program switches them on.
package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/pprof"
	"runtime"
	"strings"
	"sync"
	"time"
)

// contend makes four goroutines queue for one lock.
func contend() {
	var mu sync.Mutex
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 5 {
				mu.Lock()
				time.Sleep(5 * time.Millisecond)
				mu.Unlock()
			}
		})
	}
	wg.Wait()
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /debug/pprof/", pprof.Index)
	debug := httptest.NewServer(mux)
	defer debug.Close()

	report := func(when string) {
		for _, name := range []string{"mutex", "block"} {
			res, err := http.Get(debug.URL + "/debug/pprof/" + name + "?debug=1")
			if err != nil {
				panic(err)
			}
			body, _ := io.ReadAll(res.Body)
			res.Body.Close()
			fmt.Printf("%s: %-5s status=%d, mentions contend: %t\n",
				when, name, res.StatusCode, strings.Contains(string(body), "main.contend"))
		}
	}

	contend()
	report("before")

	runtime.SetMutexProfileFraction(1) // record every contended unlock
	runtime.SetBlockProfileRate(1)     // record every blocking event
	contend()
	report("after ")
}
