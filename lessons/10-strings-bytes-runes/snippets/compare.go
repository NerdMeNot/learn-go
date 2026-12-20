package main

import (
	"fmt"
	"strings"
)

func main() {
	a := "go"
	b := strings.ToLower("GO")
	fmt.Println("a == b:", a == b) // compares the bytes, not identity
	fmt.Println("\"Zebra\" < \"apple\":", "Zebra" < "apple")
	fmt.Println("EqualFold:", strings.EqualFold("Straße", "STRASSE"), strings.EqualFold("Go", "GO"))
}
