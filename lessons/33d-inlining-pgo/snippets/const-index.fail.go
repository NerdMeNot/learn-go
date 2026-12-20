package main

import "fmt"

func main() {
	var header [4]byte
	fmt.Println(header[4]) // an array's length is part of its type: checked while compiling
}
