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
	sc.Buffer(make([]byte, 0, 64*1024), 10*1024*1024) // allow lines up to 10 MiB
	for sc.Scan() {
		lines++
	}
	if err := sc.Err(); err != nil { // always ask why the loop stopped
		fmt.Println("scan:", err)
		return
	}
	fmt.Println("lines:", lines)
}
