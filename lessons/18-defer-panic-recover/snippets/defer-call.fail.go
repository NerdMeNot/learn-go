package main

import (
	"fmt"
	"os"
)

func main() {
	f, err := os.CreateTemp("", "example")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer f.Close // missing ()
	fmt.Println("created", f.Name())
}
