package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	_ = os.WriteFile("todo.txt", []byte("buy milk\ncall Ana\nfix bike\n"), 0o644)

	f, err := os.Open("todo.txt")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for n := 1; sc.Scan(); n++ {
		fmt.Println(n, sc.Text())
	}
}
