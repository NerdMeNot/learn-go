package main

import "fmt"

const (
	Small = iota * 10
	Medium
	Large
)

func main() {
	fmt.Println(Small, Medium, Large)
}
