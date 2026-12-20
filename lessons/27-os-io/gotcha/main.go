package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	// A log with a long line in the middle: one request body, 100,000 bytes.
	body := strings.Repeat("x", 100_000)
	if err := os.WriteFile("app.log", []byte("start\n"+body+"\nend\n"), 0o644); err != nil {
		fmt.Println(err)
		return
	}

	f, err := os.Open("app.log")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer f.Close()

	lines := 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		lines++
	}
	fmt.Println("lines:", lines)
}
