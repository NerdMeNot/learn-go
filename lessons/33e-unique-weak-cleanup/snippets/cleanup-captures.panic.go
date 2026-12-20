package main

import (
	"fmt"
	"runtime"
)

type File struct {
	name string
	fd   int
}

func Open(name string, fd int) *File {
	f := &File{name, fd}
	runtime.AddCleanup(f, func(fd int) {
		fmt.Println("closing", f.name, fd) // f in the closure keeps f alive for ever
	}, f.fd)
	return f
}

func main() {
	Open("data.txt", 3)
}
