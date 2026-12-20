package main

import (
	"fmt"
	"os"
	"os/exec"
	"sync"
	"time"
)

// spin keeps one CPU busy for d.
func spin(d time.Duration) {
	for start := time.Now(); time.Since(start) < d; {
	}
}

func main() {
	if os.Getenv("CHILD") == "1" {
		var wg sync.WaitGroup
		for range 8 { // 8 busy goroutines on 4 Ps: half of them wait in run queues
			wg.Go(func() { spin(300 * time.Millisecond) })
		}
		wg.Wait()
		return
	}
	// The same as running `GODEBUG=schedtrace=100 ./program` in a shell:
	// the runtime prints one line about the scheduler every 100ms, on standard error.
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), "CHILD=1", "GODEBUG=schedtrace=100")
	out, err := cmd.CombinedOutput()
	fmt.Print(string(out))
	fmt.Println("exit error:", err)
}
