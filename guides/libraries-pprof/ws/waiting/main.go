// A CPU profile counts time on the processor. Time spent waiting is not in it.
package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/pprof"
	"os"
	"time"
)

// waitForDatabase stands in for a slow query: the program only waits.
func waitForDatabase() { time.Sleep(90 * time.Millisecond) }

// hashPassword is real work for the processor.
func hashPassword() {
	sum := []byte("hunter2")
	for range 50_000 {
		next := sha256.Sum256(sum)
		sum = next[:]
	}
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /debug/pprof/profile", pprof.Profile)
	debug := httptest.NewServer(mux)
	defer debug.Close()

	// Handle "requests" one after another while the profile is being taken.
	stop, done := make(chan struct{}), make(chan struct{})
	var waiting, hashing time.Duration
	go func() {
		defer close(done)
		for {
			select {
			case <-stop:
				return
			default:
			}
			start := time.Now()
			waitForDatabase()
			middle := time.Now()
			hashPassword()
			waiting += middle.Sub(start)
			hashing += time.Since(middle)
		}
	}()

	res, err := http.Get(debug.URL + "/debug/pprof/profile?seconds=3")
	if err != nil {
		panic(err)
	}
	defer res.Body.Close()
	profile, _ := io.ReadAll(res.Body)
	close(stop)
	<-done

	fmt.Printf("in waitForDatabase: %.1fs\n", waiting.Seconds())
	fmt.Printf("in hashPassword:    %.1fs\n", hashing.Seconds())
	if err := os.WriteFile("cpu.pb.gz", profile, 0o644); err != nil {
		panic(err)
	}
}
