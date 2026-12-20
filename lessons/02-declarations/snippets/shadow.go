package main

import "fmt"

func main() {
	score := 90
	medal := "none"
	if score > 50 {
		medal := "gold"
		fmt.Println("inside:", medal)
	}
	fmt.Println("outside:", medal)
}
