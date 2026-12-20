package main

import "fmt"

func main() {
	total := 0
	add := func(n int) {
		total += n
	}

	add(5)
	add(7)
	fmt.Println("total:", total)
}
