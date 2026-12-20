package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

func count(r io.Reader) (int, error) {
	n := 0
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		n++
	}
	return n, sc.Err()
}

func main() {
	_ = os.WriteFile("todo.txt", []byte("buy milk\ncall Ana\n"), 0o644)
	f, err := os.Open("todo.txt")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer f.Close()

	fmt.Println(count(f))
	fmt.Println(count(strings.NewReader("one\ntwo\nthree\n")))
}
