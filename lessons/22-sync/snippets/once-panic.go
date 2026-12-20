package main

import (
	"fmt"
	"sync"
)

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: panicked with %q\n", name, r)
		} else {
			fmt.Printf("%s: returned normally\n", name)
		}
	}()
	f()
}

func main() {
	var once sync.Once
	setup := func() { panic("setup failed") }
	try("Once.Do, 1st call", func() { once.Do(setup) })
	try("Once.Do, 2nd call", func() { once.Do(setup) }) // counts as done: setup never runs again

	f := sync.OnceFunc(setup)
	try("OnceFunc, 1st call", f)
	try("OnceFunc, 2nd call", f) // panics again, with the same value
}
