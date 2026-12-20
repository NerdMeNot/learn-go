package main

import (
	_ "embed"
	"fmt"
)

func main() {
	//go:embed version.txt
	var version string
	fmt.Print(version)
}
