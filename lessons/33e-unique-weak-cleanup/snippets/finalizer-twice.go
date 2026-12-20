package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

type File struct{ fd int }

func main() {
	if os.Getenv("CHILD") == "1" {
		f := &File{fd: 3}
		runtime.SetFinalizer(f, func(f *File) { println("closing", f.fd) })
		runtime.SetFinalizer(f, func(f *File) { println("logging", f.fd) }) // a second one
		return
	}
	// Run the lines above as a child process, and show the first line of what it printed:
	// a fatal error is followed by every goroutine's stack, which changes from run to run.
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), "CHILD=1")
	out, err := cmd.CombinedOutput()
	first, _, _ := strings.Cut(string(out), "\n")
	fmt.Println(first)
	fmt.Println("exit error:", err)
}
