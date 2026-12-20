// night replays a minute in the life of the contacts service. It plays three parts: the users
// (a small upload every second, and one 50 MB file 31 seconds in), Kubernetes (if the service
// dies, start it again), and the dashboard (read the container's memory use, draw it).
//
//	./bin/night                 look at the memory every 15 seconds, for a minute
//	./bin/night -every 100ms    the same, but look ten times a second, around the big upload
//	./bin/night -app capped     the same, with a different version of the service
//
// It's scaffolding for the article. The interesting code is in app/.
package main

import (
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

var (
	name     *string
	restarts atomic.Int32
	backUp   atomic.Int64
	app      *exec.Cmd
	mu       sync.Mutex // guards app
	over     bool
)

func main() {
	every := flag.Duration("every", 15*time.Second, "how often the dashboard looks")
	name = flag.String("app", "readall", "which version of the service to run")
	flag.Parse()

	app = start()
	go func() { // Kubernetes
		for {
			app.Wait()
			mu.Lock()
			if over {
				mu.Unlock()
				return
			}
			status := app.ProcessState.Sys().(syscall.WaitStatus)
			say("the service died, exit code %d. starting it again", 128+int(status.Signal()))
			restarts.Add(1)
			app = start()
			say("the service is back up")
			backUp.Store(time.Now().UnixNano())
			mu.Unlock()
		}
	}()
	defer func() {
		mu.Lock()
		defer mu.Unlock()
		over = true
		app.Process.Kill()
		for { // don't leave until the port is free for the next run
			c, err := net.Dial("tcp", "127.0.0.1:8080")
			if err != nil {
				return
			}
			c.Close()
			time.Sleep(50 * time.Millisecond)
		}
	}()
	go func() { // the users
		for {
			time.Sleep(time.Second)
			upload(20<<10, 0)
		}
	}()
	time.Sleep(2 * time.Second) // let things settle

	close := *every < time.Second
	big, from, to := 31*time.Second, time.Duration(0), 60*time.Second
	if close {
		from, to = 30*time.Second, 90*time.Second
	}
	t0 := time.Now().Add(-from)
	begin = t0
	if close {
		quiet.Store(false)
	}
	go func() {
		time.Sleep(time.Until(t0.Add(big)))
		say("someone uploads everyone.csv, 50 MB")
		upload(50<<20, 25<<20) // over office wifi, at 25 MB a second
	}()

	fmt.Printf("  time   memory in use, out of %d MB\n", limit()>>20)
	highest := 0
	for at := from; at <= to; at += *every {
		time.Sleep(time.Until(t0.Add(at)))
		pct := percent()
		if close {
			// stop a moment after the service has come back
			if up := backUp.Load(); up > 0 && time.Since(time.Unix(0, up)) > time.Second {
				break
			}
			// A container that's out of memory can freeze everyone in it for a moment, this
			// program included. Print when we really looked, and skip any looks we missed.
			at = time.Since(t0).Truncate(*every)
		}
		highest = max(highest, pct)
		bar := strings.Repeat("█", (pct+2)/5) + strings.Repeat("░", 20-(pct+2)/5)
		if close {
			fmt.Printf("  %4.1fs  %s %3d%%\n", at.Seconds(), bar, pct)
		} else {
			fmt.Printf("  %d:%02d   %s %3d%%\n", int(at.Minutes()), int(at.Seconds())%60, bar, pct)
		}
	}
	fmt.Printf("\nthe highest this dashboard ever saw: %d%%\n", highest)
	fmt.Printf("times the service was restarted:     %d\n", restarts.Load())
}

var (
	begin time.Time
	quiet atomic.Bool
)

func init() { quiet.Store(true) }

// say narrates what's happening, but only in the close-up. A dashboard doesn't get subtitles.
func say(format string, args ...any) {
	if !quiet.Load() {
		fmt.Printf("  %4.1fs  -- %s\n", time.Since(begin).Seconds(), fmt.Sprintf(format, args...))
	}
}

func start() *exec.Cmd {
	app := exec.Command("bin/" + *name)
	if err := app.Start(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	for {
		c, err := net.Dial("tcp", "127.0.0.1:8080")
		if err == nil {
			c.Close()
			return app
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func upload(size, perSecond int64) {
	res, err := http.Post("http://127.0.0.1:8080/import", "text/csv", &csv{left: size, perSecond: perSecond, began: time.Now()})
	if err == nil {
		io.Copy(io.Discard, res.Body)
		res.Body.Close()
	}
}

// csv makes up a file of contacts as it's read, so that the uploader needs almost no memory.
type csv struct {
	left, sent, perSecond int64
	began                 time.Time
	row                   int
	buf                   []byte
}

func (c *csv) Read(p []byte) (int, error) {
	if len(c.buf) == 0 {
		if c.left <= 0 {
			return 0, io.EOF
		}
		if c.perSecond > 0 {
			time.Sleep(time.Until(c.began.Add(time.Duration(c.sent) * time.Second / time.Duration(c.perSecond))))
		}
		for len(c.buf) < 32<<10 && c.left > 0 {
			before := len(c.buf)
			n := strconv.Itoa(1_000_000 + c.row)
			c.buf = append(c.buf, n+",Person"+n+"@Example.com,Person,2026-12-17\n"...)
			c.left -= int64(len(c.buf) - before)
			c.sent += int64(len(c.buf) - before)
			c.row++
		}
	}
	n := copy(p, c.buf)
	c.buf = append(c.buf[:0], c.buf[n:]...)
	return n, nil
}

// percent is how much of its memory limit this container is using, right now.
func percent() int {
	return int((read("memory.current")*100 + limit()/2) / limit())
}

func limit() int64 { return read("memory.max") }

func read(file string) int64 {
	b, err := os.ReadFile("/sys/fs/cgroup/" + file)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	n, err := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	return n
}
