// load sends an order to the server every 10ms, each on its own connection. When they've
// all finished, one way or another, it counts what happened to them, and checks
// charges.txt to see whether the ones that got no answer had been charged.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Every order is from a different person, so no two of them share a connection.
var client = &http.Client{
	Timeout:   30 * time.Second,
	Transport: &http.Transport{DisableKeepAlives: true},
}

type result struct {
	order   string
	version string // which version of the server answered, if one did
	err     error
}

func buy(order string) result {
	resp, err := client.PostForm("http://127.0.0.1:8080/buy", url.Values{"order": {order}})
	if err != nil {
		return result{order: order, err: err}
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return result{order: order, err: err}
	}
	if resp.StatusCode != 200 {
		return result{order: order, err: errors.New(resp.Status)}
	}
	return result{order: order, version: strings.TrimSpace(string(body))}
}

func main() {
	howLong := flag.Duration("for", 8*time.Second, "how long to keep sending orders")
	flag.Parse()

	n := int(*howLong / (10 * time.Millisecond))
	results := make([]result, n)
	var wg sync.WaitGroup
	start := time.Now()
	for i := range n {
		time.Sleep(time.Until(start.Add(time.Duration(i) * 10 * time.Millisecond)))
		order := fmt.Sprintf("order-%d", i)
		if i == 200 {
			order = "the-slow-one" // sent two seconds in, takes three seconds
		}
		wg.Go(func() { results[i] = buy(order) })
	}
	wg.Wait()

	charged := map[string]bool{}
	if data, err := os.ReadFile("charges.txt"); err == nil {
		for _, order := range strings.Fields(string(data)) {
			charged[order] = true
		}
	}

	describe := func(r result) string {
		switch {
		case r.err == nil:
			return "answered by " + r.version
		case charged[r.order]:
			return "charged, no answer"
		case errors.Is(r.err, syscall.ECONNREFUSED):
			return "connection refused"
		case errors.Is(r.err, syscall.ECONNRESET), errors.Is(r.err, io.EOF):
			return "hung up on, not charged"
		default:
			return r.err.Error()
		}
	}

	answered := map[string]int{}
	bad := map[string]int{}
	failed, slow := 0, ""
	for _, r := range results {
		if r.err == nil {
			answered[r.version]++
		} else {
			bad[describe(r)]++
			failed++
		}
		if r.order == "the-slow-one" {
			slow = describe(r)
		}
	}

	fmt.Printf("\n%d orders\n\n", n)
	versions := make([]string, 0, len(answered))
	for v := range answered {
		versions = append(versions, v)
	}
	slices.Sort(versions)
	if len(versions) > 3 {
		fmt.Printf("  %4d  answered, by %d different versions of the server\n", n-failed, len(versions))
	} else {
		for _, v := range versions {
			fmt.Printf("  %4d  answered by %s\n", answered[v], v)
		}
	}
	for _, what := range []string{"connection refused", "hung up on, not charged", "charged, no answer"} {
		if bad[what] > 0 {
			fmt.Printf("  %4d  %s\n", bad[what], what)
			delete(bad, what)
		}
	}
	for what, k := range bad {
		fmt.Printf("  %4d  %s\n", k, what)
	}
	fmt.Printf("\nrequests failed: %d\n", failed)
	if slow != "" {
		fmt.Printf("the slow one: %s\n", slow)
	}
}
