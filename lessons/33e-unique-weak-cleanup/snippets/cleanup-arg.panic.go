package main

import "runtime"

type File struct{ fd int }

func main() {
	f := &File{fd: 3}
	runtime.AddCleanup(f, func(f *File) { println("closing", f.fd) }, f) // the object as arg
}
