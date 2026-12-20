package main

import (
	"fmt"
	"os"
)

func main() {
	f, err := os.Open("settings.json")
	defer f.Close() // f is nil when Open failed
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("opened", f.Name())
}
