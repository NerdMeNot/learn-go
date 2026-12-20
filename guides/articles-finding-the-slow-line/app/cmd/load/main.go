// Command load sends a fixed number of requests at a fixed concurrency and
// reports throughput and latency percentiles. Give it one or more servers as
// name=url; with several, it runs their rounds in turn (A B A B ...) so that
// whatever else the machine is doing hits them all alike.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var queries = []string{
	"q=lamp&sort=price",
	"category=garden&max_price=40&sort=rating",
	"q=steel&min_rating=4&sort=price",
	"category=kitchen&sort=name&limit=50",
	"q=oak",
	"max_price=15&sort=rating",
	"category=tools&q=set&sort=price",
	"min_rating=4.5&sort=rating&limit=10",
}

type target struct{ name, url string }

type round struct {
	rps           float64
	p50, p90, p99 time.Duration
	errors        int
}

var client = &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: 1000}}

func get(url string) error {
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if _, err := io.Copy(io.Discard, resp.Body); err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	return nil
}

// run sends n requests from c workers and times each one.
func run(base string, n, c int) round {
	lat := make([]time.Duration, n)
	var next, errs atomic.Int64
	var wg sync.WaitGroup
	start := time.Now()
	for range c {
		wg.Go(func() {
			for {
				i := int(next.Add(1)) - 1
				if i >= n {
					return
				}
				t := time.Now()
				if err := get(base + "/search?" + queries[i%len(queries)]); err != nil {
					errs.Add(1)
				}
				lat[i] = time.Since(t)
			}
		})
	}
	wg.Wait()
	elapsed := time.Since(start)
	slices.Sort(lat)
	at := func(p float64) time.Duration { return lat[int(p*float64(n-1))] }
	return round{rps: float64(n) / elapsed.Seconds(), p50: at(0.50), p90: at(0.90), p99: at(0.99), errors: int(errs.Load())}
}

type stats struct {
	GCCycles     uint64  `json:"gc_cycles"`
	AllocBytes   uint64  `json:"alloc_bytes"`
	AllocObjects uint64  `json:"alloc_objects"`
	GCCPU        float64 `json:"gc_cpu_seconds"`
	TotalCPU     float64 `json:"total_cpu_seconds"`
	IdleCPU      float64 `json:"idle_cpu_seconds"`
	MaxRSS       int64   `json:"max_rss_bytes"`
}

func readStats(base string) stats {
	var s stats
	resp, err := client.Get(base + "/debug/runtime")
	if err != nil {
		fmt.Fprintln(os.Stderr, "stats:", err)
		os.Exit(1)
	}
	defer resp.Body.Close()
	json.NewDecoder(resp.Body).Decode(&s)
	return s
}

// profile keeps c workers busy while it downloads a CPU profile and a mutex
// profile covering the same seconds.
func profile(base string, c, seconds int, cpuFile, mutexFile string) {
	done := make(chan struct{})
	var wg sync.WaitGroup
	for range c {
		wg.Go(func() {
			for i := 0; ; i++ {
				select {
				case <-done:
					return
				default:
					get(base + "/search?" + queries[i%len(queries)])
				}
			}
		})
	}
	var pw sync.WaitGroup
	save := func(path, file string) {
		if file == "" {
			return
		}
		pw.Go(func() {
			resp, err := client.Get(fmt.Sprintf("%s/debug/pprof/%s?seconds=%d", base, path, seconds))
			if err != nil {
				fmt.Fprintln(os.Stderr, "profile:", err)
				os.Exit(1)
			}
			defer resp.Body.Close()
			f, _ := os.Create(file)
			io.Copy(f, resp.Body)
			f.Close()
		})
	}
	save("profile", cpuFile)
	save("mutex", mutexFile)
	pw.Wait()
	close(done)
	wg.Wait()
	fmt.Printf("profiled %s for %ds under load (%d workers)\n", base, seconds, c)
}

func ms(d time.Duration) string { return fmt.Sprintf("%.1fms", float64(d.Microseconds())/1000) }

func main() {
	n := flag.Int("n", 2000, "requests per round")
	c := flag.Int("c", 50, "concurrent workers")
	rounds := flag.Int("rounds", 1, "rounds per server")
	warmup := flag.Int("warmup", 200, "requests sent to each server first, not counted")
	showStats := flag.Bool("stats", false, "report the server's runtime counters per 10,000 requests")
	cpuFile := flag.String("cpuprofile", "", "write the server's CPU profile under load to this file")
	mutexFile := flag.String("mutexprofile", "", "write the server's mutex profile under load to this file")
	seconds := flag.Int("seconds", 3, "how long to profile for")
	flag.Parse()

	var targets []target
	for _, a := range flag.Args() {
		name, url, ok := strings.Cut(a, "=")
		if !ok {
			name, url = a, a
		}
		targets = append(targets, target{name, url})
	}
	if len(targets) == 0 {
		fmt.Fprintln(os.Stderr, "usage: load [flags] name=http://host:port ...")
		os.Exit(2)
	}

	for _, t := range targets {
		run(t.url, *warmup, *c)
	}
	if *cpuFile != "" || *mutexFile != "" {
		profile(targets[0].url, *c, *seconds, *cpuFile, *mutexFile)
	}
	if *rounds == 0 {
		return
	}
	results := make([][]round, len(targets))
	totals := make([]stats, len(targets))
	elapsed := make([]time.Duration, len(targets))
	fmt.Printf("%d requests per round, %d workers\n", *n, *c)
	fmt.Printf("%-8s %5s %8s %8s %8s %8s %6s\n", "server", "round", "req/s", "p50", "p90", "p99", "errors")
	for r := range *rounds {
		for i, t := range targets {
			before := readStats(t.url)
			start := time.Now()
			res := run(t.url, *n, *c)
			elapsed[i] += time.Since(start)
			after := readStats(t.url)
			results[i] = append(results[i], res)
			totals[i].GCCycles += after.GCCycles - before.GCCycles
			totals[i].AllocBytes += after.AllocBytes - before.AllocBytes
			totals[i].AllocObjects += after.AllocObjects - before.AllocObjects
			totals[i].GCCPU += after.GCCPU - before.GCCPU
			totals[i].TotalCPU += after.TotalCPU - before.TotalCPU
			totals[i].IdleCPU += after.IdleCPU - before.IdleCPU
			totals[i].MaxRSS = after.MaxRSS
			fmt.Printf("%-8s %5d %8.0f %8s %8s %8s %6d\n", t.name, r+1, res.rps, ms(res.p50), ms(res.p90), ms(res.p99), res.errors)
		}
	}

	if *showStats {
		fmt.Println()
		fmt.Println("server counters (from /debug/runtime), all rounds:")
		fmt.Printf("%-8s %10s %8s %11s %7s %12s %9s\n", "server", "allocs/req", "KiB/req", "GC/10k req", "GC CPU", "alloc MiB/s", "max RSS")
		for i, t := range targets {
			total := float64(*n * *rounds)
			s := totals[i]
			fmt.Printf("%-8s %10.0f %8.1f %11.0f %6.1f%% %12.0f %5d MiB\n", t.name,
				float64(s.AllocObjects)/total, float64(s.AllocBytes)/total/1024,
				float64(s.GCCycles)/total*10000, 100*s.GCCPU/(s.TotalCPU-s.IdleCPU),
				float64(s.AllocBytes)/elapsed[i].Seconds()/(1<<20), s.MaxRSS>>20)
		}
	}

	// With more than one server, compare each to the first, round by round.
	for i := 1; i < len(targets); i++ {
		var rps, p99 []float64
		for r := range *rounds {
			rps = append(rps, results[i][r].rps/results[0][r].rps)
			p99 = append(p99, float64(results[i][r].p99)/float64(results[0][r].p99))
		}
		fmt.Printf("\n%s vs %s, %d rounds each:\n", targets[i].name, targets[0].name, *rounds)
		fmt.Printf("  throughput  x%.2f  (rounds ranged x%.2f to x%.2f)\n", median(rps), slices.Min(rps), slices.Max(rps))
		fmt.Printf("  p99 latency x%.2f  (rounds ranged x%.2f to x%.2f)\n", median(p99), slices.Min(p99), slices.Max(p99))
	}
}

func median(v []float64) float64 {
	s := slices.Sorted(slices.Values(v))
	if len(s)%2 == 1 {
		return s[len(s)/2]
	}
	return (s[len(s)/2-1] + s[len(s)/2]) / 2
}
