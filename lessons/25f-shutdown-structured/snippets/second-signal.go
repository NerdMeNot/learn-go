package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"time"
)

func child() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	fmt.Println("child: ready")
	<-ctx.Done()
	stop() // from here on, Ctrl-C has its default effect again: exit
	fmt.Println("child: shutting down (Ctrl-C again to force)")
	time.Sleep(time.Hour) // a shutdown that takes too long
	fmt.Println("child: done")
}

func main() {
	if os.Getenv("CHILD") != "" {
		child()
		return
	}
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), "CHILD=1")
	pipe, _ := cmd.StdoutPipe()
	cmd.Start()
	lines := bufio.NewScanner(pipe)
	for lines.Scan() {
		fmt.Println(lines.Text())
		switch {
		case lines.Text() == "child: ready":
			fmt.Println("parent: Ctrl-C")
			cmd.Process.Signal(os.Interrupt) // the first: graceful
		case strings.HasPrefix(lines.Text(), "child: shutting down"):
			fmt.Println("parent: Ctrl-C")
			cmd.Process.Signal(os.Interrupt) // the second: the default action
		}
	}
	fmt.Println("parent: child exit:", cmd.Wait())
}
