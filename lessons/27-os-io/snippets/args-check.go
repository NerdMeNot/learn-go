package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("tell me a task to add")
		return
	}
	fmt.Println("adding:", os.Args[1])
}
