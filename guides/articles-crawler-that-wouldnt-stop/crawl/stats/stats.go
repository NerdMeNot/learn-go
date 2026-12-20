// Package stats reads what a running program is holding: goroutines, memory, open files.
package stats

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"runtime/pprof"
	"slices"
	"strings"
)

// Goroutines is how many goroutines exist right now.
func Goroutines() int { return runtime.NumGoroutine() }

// MemMB is the memory the Go runtime has obtained from the operating system, in MB.
func MemMB() int {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return int(m.Sys >> 20)
}

// OpenFiles is how many file descriptors the process has open (sockets count).
// It reads /proc/self/fd, so it works on Linux only.
func OpenFiles() int {
	fds, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		return -1
	}
	return len(fds)
}

// Where prints where this program's goroutines are right now: for each goroutine that is
// running code from package main, what it is waiting on and at which line, counted.
func Where(w io.Writer) {
	var dump bytes.Buffer
	pprof.Lookup("goroutine").WriteTo(&dump, 2) // the same dump Ctrl-\ (SIGQUIT) prints
	for _, l := range Summarize(dump.String()) {
		fmt.Fprintln(w, l)
	}
}

var header = regexp.MustCompile(`^goroutine \d+ .*?\[([^,\]]+)`)

// Summarize reads a goroutine dump (from pprof at debug=2, or the one a Go program prints
// on SIGQUIT) and counts the goroutines by state and by the first line of package main
// on their stack. Goroutines with no frame in main are counted together at the end.
func Summarize(dump string) []string {
	counts := map[string]int{}
	other := 0
	for _, block := range strings.Split(dump, "\n\n") {
		lines := strings.Split(strings.TrimSpace(block), "\n")
		m := header.FindStringSubmatch(lines[0])
		if m == nil {
			continue
		}
		where := ""
		for i := 1; i+1 < len(lines); i++ {
			if strings.HasPrefix(lines[i], "main.") {
				fn := lines[i][:strings.LastIndex(lines[i], "(")]
				file := strings.Fields(lines[i+1])[0]
				where = fmt.Sprintf("%-22s %-16s %s", "["+m[1]+"]", fn, filepath.Base(file))
				break
			}
		}
		if where == "" {
			other++
			continue
		}
		counts[where]++
	}
	var out []string
	for where, n := range counts {
		out = append(out, fmt.Sprintf("%3d  %s", n, where))
	}
	slices.Sort(out)
	slices.Reverse(out)
	return append(out, fmt.Sprintf("%3d  others (net/http, httptest, the runtime)", other))
}
