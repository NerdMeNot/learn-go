package main

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
)

func main() {
	err := os.WriteFile("notes.txt", []byte("buy milk\ncall ana\n\nfix bike\n"), 0o644)
	if err != nil {
		fmt.Println("write:", err)
		return
	}

	data, err := os.ReadFile("notes.txt") // the whole file at once
	if err != nil {
		fmt.Println("read:", err)
		return
	}
	fmt.Printf("%d bytes, %d lines\n", len(data), strings.Count(string(data), "\n"))

	f, err := os.Open("notes.txt") // or a line at a time
	if err != nil {
		fmt.Println("open:", err)
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for n := 1; sc.Scan(); n++ {
		if sc.Text() != "" {
			fmt.Printf("%d: %s\n", n, sc.Text())
		}
	}
	if err := sc.Err(); err != nil {
		fmt.Println("scan:", err)
	}

	_, err = os.ReadFile("missing.txt")
	fmt.Println(err)
	fmt.Println("does not exist?", errors.Is(err, fs.ErrNotExist))
}
