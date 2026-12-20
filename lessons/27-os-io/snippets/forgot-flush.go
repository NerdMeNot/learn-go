package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	f, err := os.Create("todo.txt")
	if err != nil {
		fmt.Println(err)
		return
	}
	w := bufio.NewWriter(f)
	fmt.Fprintln(w, "buy milk")
	if err := f.Close(); err != nil {
		fmt.Println(err)
	}

	data, _ := os.ReadFile("todo.txt")
	fmt.Printf("in the file: %d bytes\n", len(data))
	fmt.Println("still waiting:", w.Buffered(), "bytes")
}
