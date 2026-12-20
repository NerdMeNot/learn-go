package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"time"
)

// child spins in one goroutine and checks whether main still gets to run.
func child(yield bool) {
	runtime.GOMAXPROCS(1)
	go func() {
		for { // no function calls, no channel, no sleep...
			if yield {
				runtime.Gosched() // ...unless it offers to step aside
			}
		}
	}()
	time.Sleep(time.Millisecond) // main needs the only thread back to go on
	fmt.Println("main ran again")
}

// run starts this program again with GODEBUG set, and kills it after two seconds.
func run(godebug, yield string) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0])
	cmd.Env = append(os.Environ(), "CHILD=1", "YIELD="+yield, "GODEBUG="+godebug)
	out, _ := cmd.CombinedOutput()
	fmt.Printf("GODEBUG=%q, Gosched in the loop: %s\n  ", godebug, yield)
	if ctx.Err() != nil {
		fmt.Println("killed after 2s: main never ran again")
		return
	}
	fmt.Print(string(out))
}

func main() {
	if os.Getenv("CHILD") == "1" {
		child(os.Getenv("YIELD") == "yes")
		return
	}
	run("", "no")
	run("asyncpreemptoff=1", "no")
	run("asyncpreemptoff=1", "yes")
}
