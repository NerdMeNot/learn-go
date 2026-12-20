package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	pasted := strings.Repeat("x", 70_000) // one very long task
	_ = os.WriteFile("todo.txt", []byte("buy milk\n"+pasted+"\nfix bike\n"), 0o644)

	f, err := os.Open("todo.txt")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer f.Close()

	tasks := 0
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1024*1024) // lines up to 1 MiB
	for sc.Scan() {
		tasks++
	}
	if err := sc.Err(); err != nil {
		fmt.Println("reading:", err)
		return
	}
	fmt.Println("tasks:", tasks)
}
