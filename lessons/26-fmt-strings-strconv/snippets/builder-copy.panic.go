package main

import (
	"fmt"
	"strings"
)

func addLine(b strings.Builder, line string) { // b is a copy
	b.WriteString(line + "\n")
}

func main() {
	var b strings.Builder
	b.WriteString("header\n")
	addLine(b, "body")
	fmt.Print(b.String())
}
