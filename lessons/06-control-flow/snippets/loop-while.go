package main

import "fmt"

func main() {
	saved := 0
	weeks := 0
	for saved < 100 {
		saved += 30
		weeks++
	}
	fmt.Println("saved", saved, "in", weeks, "weeks")
}
