package main

import "fmt"

func main() {
	saved := 0
	for {
		saved += 30
		fmt.Println("saved", saved)
		if saved >= 100 {
			break
		}
	}
	fmt.Println("enough")
}
