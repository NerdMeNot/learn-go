package main

import "fmt"

func logPanic() {
	if r := recover(); r != nil {
		fmt.Println("recovered:", r)
	}
}

func main() {
	defer logPanic() // logPanic is the deferred function, so recover works
	fmt.Println("recover outside a panic:", recover())
	panic("something broke")
}
