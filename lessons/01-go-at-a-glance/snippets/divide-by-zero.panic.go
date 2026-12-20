package main

import "fmt"

func divide(a, b int) (int, int) {
	return a / b, a % b
}

func main() {
	people := 0
	fmt.Println("sharing 17 slices")
	each, left := divide(17, people)
	fmt.Println(each, left)
}
