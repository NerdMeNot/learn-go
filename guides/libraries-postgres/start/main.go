package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("usage: userapp EMAIL")
		os.Exit(2)
	}
	fmt.Println("looking up", os.Args[1])
}
