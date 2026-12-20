package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime/trace"
	"strings"
	"sync"
	"time"
)

var mu sync.Mutex

// serve handles one request. Request 7 finds the lock held for a long time.
func serve(id int) {
	if id == 7 {
		go func() { mu.Lock(); time.Sleep(80 * time.Millisecond); mu.Unlock() }()
		time.Sleep(time.Millisecond)
	}
	mu.Lock()
	time.Sleep(2 * time.Millisecond) // the real work
	mu.Unlock()
}

func main() {
	// Keep the last second or so of trace in memory, never more than about 4 MiB.
	fr := trace.NewFlightRecorder(trace.FlightRecorderConfig{MinAge: time.Second, MaxBytes: 4 << 20})
	if err := fr.Start(); err != nil {
		panic(err)
	}
	defer fr.Stop()

	snapshots := 0
	for id := range 10 {
		start := time.Now()
		serve(id)
		if time.Since(start) > 50*time.Millisecond && snapshots == 0 {
			f, _ := os.Create("slow.trace")
			n, err := fr.WriteTo(f) // the recent past, written only now that it matters
			f.Close()
			if err != nil {
				panic(err)
			}
			snapshots++
			fmt.Printf("request %d was slow: snapshot written, more than 0 bytes: %v\n", id, n > 0)
		}
	}
	fmt.Println("snapshots written:", snapshots)

	// What the snapshot says about waiting: go tool trace -pprof=sync, then pprof -top.
	profile, err := exec.Command("go", "tool", "trace", "-pprof=sync", "slow.trace").Output()
	if err != nil {
		panic(err)
	}
	os.WriteFile("sync.pprof", profile, 0o644)
	out, _ := exec.Command("go", "tool", "pprof", "-top", "sync.pprof").CombinedOutput()
	for line := range strings.Lines(string(out)) {
		if strings.Contains(line, "main.") || strings.Contains(line, "sync.") || strings.Contains(line, "flat%") {
			fmt.Print(line)
		}
	}
}
