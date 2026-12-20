package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	fmt.Println("len(os.Args):", len(os.Args))
	fmt.Println("os.Args[0]:", filepath.Base(os.Args[0])) // the program itself
	fmt.Println("arguments:", os.Args[1:])
}
