package main

import (
	"fmt"
	"os"
)

func main() {
	tasks := "buy milk\ncall Ana\n"

	err := os.WriteFile("todo.txt", []byte(tasks), 0o644)
	if err != nil {
		fmt.Println(err)
		return
	}

	data, err := os.ReadFile("todo.txt") // the whole file
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(len(data), "bytes")
	fmt.Print(string(data))
}
