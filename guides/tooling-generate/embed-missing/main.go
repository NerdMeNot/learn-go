package main

import (
	_ "embed"
	"fmt"
)

//go:embed VERSION.txt
var version string

func main() { fmt.Print(version) }
