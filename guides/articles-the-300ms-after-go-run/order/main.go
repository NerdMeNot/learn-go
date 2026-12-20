package main

import "fmt"

func main() {
	fmt.Println("hello from main")
}

func init() {
	fmt.Println("hello from init")
}

var port = readPort()

func readPort() int {
	fmt.Println("hello from a variable")
	return 8080
}
