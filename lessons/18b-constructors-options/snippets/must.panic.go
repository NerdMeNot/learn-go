package main

import (
	"fmt"
	"regexp"
)

var word = regexp.MustCompile(`([a-z]+`) // a typo: no closing )

func main() {
	fmt.Println("main never starts:", word)
}
