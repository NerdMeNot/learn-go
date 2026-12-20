package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"
)

// The same binary runs as a parent and, with CHILD set, as the child the
// parent sends signals to, so each case below is a real separate process.
func child(mode string) {
	defer fmt.Println("child: deferred cleanup ran")
	if mode == "none" {
		fmt.Println("child: ready")
		time.Sleep(time.Hour)
		return
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM)
	defer stop()
	fmt.Println("child: ready")
	<-ctx.Done()
	fmt.Println("child:", context.Cause(ctx), "- shutting down")
}

func run(mode string, sig syscall.Signal) {
	fmt.Printf("== handler: %s, sent: %v\n", mode, sig)
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), "CHILD="+mode)
	pipe, _ := cmd.StdoutPipe()
	cmd.Start()
	lines := bufio.NewScanner(pipe)
	for lines.Scan() { // print the child's lines; signal it once it is listening
		fmt.Println(lines.Text())
		if lines.Text() == "child: ready" {
			cmd.Process.Signal(sig)
		}
	}
	fmt.Println("parent: child exit:", cmd.Wait())
}

func main() {
	if mode := os.Getenv("CHILD"); mode != "" {
		child(mode)
		return
	}
	run("none", syscall.SIGTERM)
	run("SIGTERM", syscall.SIGTERM)
	run("SIGTERM", syscall.SIGKILL)
}
