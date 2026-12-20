package main

import "fmt"

func main() {
	saved := 0
	while saved < 100 {
		saved += 30
	}
	fmt.Println("saved", saved)
}
