package main

import (
	"fmt"
	"os"
)

func main() {
	_ = os.WriteFile("todo.txt", []byte("buy milk\n"), 0o644)

	f, err := os.OpenFile("todo.txt", os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Fprintln(f, "call Ana")
	f.Close()

	data, _ := os.ReadFile("todo.txt")
	fmt.Print(string(data))
}
