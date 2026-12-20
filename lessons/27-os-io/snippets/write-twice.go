package main

import (
	"fmt"
	"os"
)

func main() {
	_ = os.WriteFile("todo.txt", []byte("buy milk\n"), 0o644)
	_ = os.WriteFile("todo.txt", []byte("call Ana\n"), 0o644)

	data, _ := os.ReadFile("todo.txt")
	fmt.Print(string(data))
}
