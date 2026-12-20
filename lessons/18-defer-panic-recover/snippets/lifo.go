package main

import "fmt"

func main() {
	fmt.Println("open the cupboard")
	defer fmt.Println("close the cupboard")

	fmt.Println("open the flour")
	defer fmt.Println("close the flour")

	fmt.Println("measure the flour")
}
