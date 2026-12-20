package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

func main() {
	_, err := os.Open("missing.txt")
	var pe *fs.PathError
	if errors.As(err, pe) { // should be &pe
		fmt.Println("path:", pe.Path)
	}
}
