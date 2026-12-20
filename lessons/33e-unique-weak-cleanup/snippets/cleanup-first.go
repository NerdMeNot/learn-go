package main

import (
	"fmt"
	"runtime"
)

type File struct{ name string }

func main() {
	done := make(chan string)
	f := &File{"data.txt"}

	// Once f is garbage, call this function with f's name.
	runtime.AddCleanup(f, func(name string) { done <- name }, f.name)

	f = nil      // nothing points at the File now
	runtime.GC() // ask for a collection, so we don't wait for one
	fmt.Println("cleaned up:", <-done)
}
