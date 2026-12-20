package main

import (
	"fmt"
	"os"
)

func main() {
	task := os.Args[1] // the first word after the program's name
	fmt.Println("adding:", task)
}
