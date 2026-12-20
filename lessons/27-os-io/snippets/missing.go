package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

func main() {
	_, err := os.ReadFile("shopping.txt") // nobody has made this file
	fmt.Println(err)

	if errors.Is(err, fs.ErrNotExist) {
		fmt.Println("no list yet, starting a new one")
	}
}
