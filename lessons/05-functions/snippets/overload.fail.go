package main

import "fmt"

func greet(name string) string {
	return "hello, " + name
}

func greet(first, last string) string {
	return "hello, " + first + " " + last
}

func main() {
	fmt.Println(greet("Ada"))
}
