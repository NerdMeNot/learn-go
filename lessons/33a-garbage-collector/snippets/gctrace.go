package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
)

var live [][]byte

// work keeps 8 MB alive and makes 64 MB of garbage, then forces one collection.
func work() {
	for range 8 << 10 {
		live = append(live, make([]byte, 1024))
	}
	var sink []byte
	for range 64 << 10 {
		sink = make([]byte, 1024)
	}
	_ = sink
	runtime.GC()
}

func main() {
	if os.Getenv("CHILD") == "1" {
		work()
		return
	}
	// GODEBUG is read when a program starts, so run this same program again
	// with it set, exactly as `GODEBUG=gctrace=1 ./prog` would in a shell.
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), "CHILD=1", "GODEBUG=gctrace=1")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stdout // the trace goes to standard error
	if err := cmd.Run(); err != nil {
		fmt.Println("error:", err)
	}
}
