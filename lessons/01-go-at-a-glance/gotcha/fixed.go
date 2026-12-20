package main

import "fmt"

func main() {
	total := 0
	count := 0
	for n := 1; n <= 4; n++ {
		total += n
		count++
	}
	fmt.Println("total:", total, "count:", count)
}
