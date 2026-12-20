// bfbench: how long does one call take, straight to the stand-in and through Bifrost?
// It sends the same small request N times to each address, alternating between them so that
// whatever else the machine is doing lands on both, and prints percentiles of the whole round trip.
package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strconv"
	"time"
)

const body = `{"model":"claude-sonnet-5-5","max_tokens":64,"messages":[{"role":"user","content":"what is a goroutine?"}]}`

func main() {
	n, _ := strconv.Atoi(os.Args[1])
	targets := []struct{ name, url string }{
		{"direct to fakeclaude", os.Args[2]},
		{"through Bifrost", os.Args[3]},
	}
	client := &http.Client{}
	one := func(url string) time.Duration {
		req, _ := http.NewRequest("POST", url, bytes.NewReader([]byte(body)))
		req.Header.Set("content-type", "application/json")
		req.Header.Set("x-api-key", "stand-in-key")
		req.Header.Set("anthropic-version", "2026-10-21")
		start := time.Now()
		resp, err := client.Do(req)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if resp.StatusCode != 200 {
			fmt.Fprintln(os.Stderr, "status", resp.StatusCode)
			os.Exit(1)
		}
		return time.Since(start)
	}
	for range 50 { // warm-up: connections, caches
		for _, t := range targets {
			one(t.url)
		}
	}
	got := make([][]time.Duration, len(targets))
	for range n {
		for i, t := range targets {
			got[i] = append(got[i], one(t.url))
		}
	}
	pct := func(d []time.Duration, p float64) time.Duration {
		s := slices.Clone(d)
		slices.Sort(s)
		return s[int(float64(len(s)-1)*p)]
	}
	fmt.Printf("%d requests each, one at a time, alternating\n", n)
	fmt.Printf("%-22s %9s %9s %9s\n", "", "median", "p95", "p99")
	for i, t := range targets {
		fmt.Printf("%-22s %9s %9s %9s\n", t.name, pct(got[i], .5).Round(time.Microsecond), pct(got[i], .95).Round(time.Microsecond), pct(got[i], .99).Round(time.Microsecond))
	}
	fmt.Printf("%-22s %9s %9s %9s\n", "difference", (pct(got[1], .5) - pct(got[0], .5)).Round(time.Microsecond), (pct(got[1], .95) - pct(got[0], .95)).Round(time.Microsecond), (pct(got[1], .99) - pct(got[0], .99)).Round(time.Microsecond))
}
