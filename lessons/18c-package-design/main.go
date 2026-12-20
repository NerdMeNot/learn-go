package main

import "fmt"

// total is declared first, but it needs base, so Go sets base first.
var total = trace("total", base*2)

var base = trace("base", 21)

// trace prints each package-level variable as it gets its value.
func trace(name string, v int) int {
	fmt.Println("set", name, "=", v)
	return v
}

// init runs once, after every package-level variable has its value.
func init() {
	fmt.Println("init: total is", total)
}

func main() {
	fmt.Println("main: total is", total)
}
