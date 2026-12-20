package main

import (
	_ "embed"
	"fmt"
)

//go:embed ../README.md
var readme string

func main() { fmt.Print(readme) }
