package main

import (
	"fmt"
	"sync"
)

// settings does its work the first time somebody asks, and remembers it.
var settings = sync.OnceValue(func() string {
	fmt.Println("(loading settings)")
	return "port 8080"
})

func main() {
	fmt.Println("main starts")
	fmt.Println(settings())
	fmt.Println(settings())
}
