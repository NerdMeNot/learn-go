package main

import "fmt"

func double(n int) {
	n = n * 2
	fmt.Println("inside: ", n)
}

func main() {
	n := 21
	double(n)
	fmt.Println("outside:", n)
}
