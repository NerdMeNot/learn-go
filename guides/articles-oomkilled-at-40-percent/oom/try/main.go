// try starts a service, uploads files to it, and tells you whether it lived.
//
//	./bin/try ./app/readall 50MB         one 50 MB file
//	./bin/try ./app/readall 50MB 50MB    two of them at the same moment
//
// It's scaffolding for the article. The interesting code is in app/.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

func main() {
	gc := flag.Bool("gc", false, "show the service's garbage collections while it works")
	sep := flag.String("sep", ",", "what the file puts between its columns")
	flag.Parse()
	bin := filepath.Join("bin", filepath.Base(flag.Arg(0)))

	app := exec.Command(bin)
	if *gc {
		app.Env = append(os.Environ(), "GODEBUG=gctrace=1")
	}
	out, err := app.StderrPipe()
	check(err)
	check(app.Start())

	var working sync.Mutex
	uploading := false
	logs := make(chan struct{})
	go func() {
		defer close(logs)
		s := bufio.NewScanner(out)
		for s.Scan() {
			line := s.Text()
			working.Lock()
			show := !strings.HasPrefix(line, "gc ") || uploading
			working.Unlock()
			if show && !strings.Contains(line, "(forced)") {
				fmt.Println("  app |", line)
			}
		}
	}()
	waitUntilUp(app.Process)

	fmt.Printf("the service is up. memory in use: %d%% of %d MB\n", percent(), read("memory.max")>>20)
	sizes := flag.Args()[1:]
	switch len(sizes) {
	case 1:
		fmt.Printf("uploading one %s file\n", sizes[0])
	default:
		fmt.Printf("uploading %d files of %s, at the same moment\n", len(sizes), sizes[0])
	}
	working.Lock()
	uploading = true
	working.Unlock()

	answers := make([]string, len(sizes))
	var wg sync.WaitGroup
	for i, size := range sizes {
		wg.Go(func() { answers[i] = upload(megabytes(size), *sep) })
	}
	wg.Wait()
	time.Sleep(300 * time.Millisecond)

	app.Process.Signal(syscall.SIGTERM)
	<-logs
	app.Wait()
	status := app.ProcessState.Sys().(syscall.WaitStatus)
	if status.Signal() == syscall.SIGTERM {
		for _, a := range answers {
			fmt.Println("answer:", a)
		}
		fmt.Println("the service is fine")
	} else {
		fmt.Printf("THE SERVICE DIED. exit code %d\n", 128+int(status.Signal()))
	}
	// Maxrss is the kernel's own note of the most memory this process ever had, in KB.
	most := app.ProcessState.SysUsage().(*syscall.Rusage).Maxrss / 1024
	fmt.Printf("at its biggest, it was using %d MB\n", most)
}

func waitUntilUp(p *os.Process) {
	for {
		c, err := net.Dial("tcp", "127.0.0.1:8080")
		if err == nil {
			c.Close()
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func upload(size int64, sep string) string {
	res, err := http.Post("http://127.0.0.1:8080/import", "text/csv", &csv{left: size, sep: sep})
	if err != nil {
		return "none. the connection dropped"
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return "none. the connection dropped"
	}
	return res.Status + ", " + strings.TrimSpace(string(body))
}

// csv makes up a file of contacts as it's read, so that the uploader needs almost no memory.
type csv struct {
	left int64
	row  int
	buf  []byte
	sep  string
}

func (c *csv) Read(p []byte) (int, error) {
	if len(c.buf) == 0 {
		if c.left <= 0 {
			return 0, io.EOF
		}
		for len(c.buf) < 32<<10 && c.left > 0 {
			before := len(c.buf)
			n := strconv.Itoa(1_000_000 + c.row)
			c.buf = append(c.buf, n+c.sep+"Person"+n+"@Example.com"+c.sep+"Person"+c.sep+"2026-12-17\n"...)
			c.left -= int64(len(c.buf) - before)
			c.row++
		}
	}
	n := copy(p, c.buf)
	c.buf = append(c.buf[:0], c.buf[n:]...)
	return n, nil
}

func megabytes(s string) int64 {
	if gb, ok := strings.CutSuffix(s, "GB"); ok {
		n, err := strconv.Atoi(gb)
		check(err)
		return int64(n) << 30
	}
	n, err := strconv.Atoi(strings.TrimSuffix(s, "MB"))
	check(err)
	return int64(n) << 20
}

// percent is how much of its memory limit this container is using, right now.
func percent() int64 {
	limit := read("memory.max")
	return (read("memory.current")*100 + limit/2) / limit
}

func read(file string) int64 {
	b, err := os.ReadFile("/sys/fs/cgroup/" + file)
	check(err)
	n, err := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64)
	check(err)
	return n
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
