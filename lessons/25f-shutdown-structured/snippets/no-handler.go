package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"time"
)

// The service: it saves an order, then tidies up.
func service() {
	defer fmt.Println("service: tidying up")
	fmt.Println("service: saving the order")
	time.Sleep(time.Second)
	fmt.Println("service: order saved")
}

func main() {
	if os.Getenv("SERVICE") != "" {
		service()
		return
	}
	// Start a copy of this program as the service.
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), "SERVICE=1")
	out, _ := cmd.StdoutPipe()
	cmd.Start()

	lines := bufio.NewScanner(out)
	lines.Scan()
	fmt.Println(lines.Text())
	cmd.Process.Signal(syscall.SIGTERM) // "please stop"
	for lines.Scan() {
		fmt.Println(lines.Text())
	}
	fmt.Println("the service ended with:", cmd.Wait())
}
