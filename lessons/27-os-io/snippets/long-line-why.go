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
	for sc.Scan() {
		tasks++
	}
	fmt.Println("tasks:", tasks)
	fmt.Println("stopped because:", sc.Err())
}
