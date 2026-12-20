package main

import (
	"bufio"
	"fmt"
	"strings"
)

func main() {
	text := "first line\r\nsecond  line\nno newline at the end"

	sc := bufio.NewScanner(strings.NewReader(text))
	for sc.Scan() {
		fmt.Printf("line %q\n", sc.Text()) // without the "\n" (or "\r\n")
	}
	if err := sc.Err(); err != nil {
		fmt.Println("error:", err)
	}

	words := bufio.NewScanner(strings.NewReader(text))
	words.Split(bufio.ScanWords)
	n := 0
	for words.Scan() {
		n++
	}
	fmt.Println("words:", n)
}
