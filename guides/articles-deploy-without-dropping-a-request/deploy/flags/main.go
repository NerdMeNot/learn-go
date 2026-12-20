// flags asks the kernel whether our listening socket is in blocking mode, before and
// after we pass a copy of it to another program.
package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"

	"golang.org/x/sys/unix"
)

func main() {
	ln, err := net.Listen("tcp", "127.0.0.1:8080")
	if err != nil {
		log.Fatal(err)
	}
	show := func(when string) {
		raw, err := ln.(*net.TCPListener).SyscallConn()
		if err != nil {
			log.Fatal(err)
		}
		var flags int
		raw.Control(func(fd uintptr) {
			flags, err = unix.FcntlInt(fd, unix.F_GETFL, 0)
		})
		if err != nil {
			log.Fatal(err)
		}
		mode := "non-blocking"
		if flags&unix.O_NONBLOCK == 0 {
			mode = "BLOCKING"
		}
		fmt.Printf("%-30s v1's socket is %s\n", when, mode)
	}

	show("just opened")

	socket, err := ln.(*net.TCPListener).File()
	if err != nil {
		log.Fatal(err)
	}
	show("after ln.File()")

	cmd := exec.Command("true") // a program that does nothing at all
	cmd.ExtraFiles = []*os.File{socket}
	if err := cmd.Run(); err != nil {
		log.Fatal(err)
	}
	show("after exec with ExtraFiles")
}
