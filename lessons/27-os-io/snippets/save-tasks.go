package main

import (
	"bufio"
	"fmt"
	"os"
)

func save(path string, tasks []string) error {
	f, err := os.Create(path) // makes the file, or empties it
	if err != nil {
		return err
	}
	defer f.Close() // covers the early returns

	w := bufio.NewWriter(f)
	for _, task := range tasks {
		fmt.Fprintln(w, task)
	}
	if err := w.Flush(); err != nil {
		return err
	}
	return f.Close() // all went well so far: did Close?
}

func main() {
	fmt.Println("save:", save("todo.txt", []string{"buy milk", "call Ana"}))
	data, _ := os.ReadFile("todo.txt")
	fmt.Print(string(data))
	fmt.Println("save:", save("lists/todo.txt", nil))
}
