package main

import "fmt"

// logPanic calls recover, but it is not the deferred function itself:
// it is called by one. recover returns nil, and the panic carries on.
func logPanic() {
	if r := recover(); r != nil {
		fmt.Println("recovered:", r)
	}
}

func main() {
	defer func() {
		logPanic()
	}()
	panic("something broke")
}
