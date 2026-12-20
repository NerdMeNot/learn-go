package main

import "fmt"

func main() {
	var days int32 = 30

	fmt.Println(days * 24 * 60 * 60 * 1000)
	fmt.Println(int64(days * 24 * 60 * 60 * 1000))
	fmt.Println(int64(days) * 24 * 60 * 60 * 1000)
}
