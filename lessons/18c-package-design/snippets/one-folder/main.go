package main

import "fmt"

func main() {
	// total lives in price.go. No import needed: same folder, same package.
	fmt.Println("total:", total([]int{30, 12}))
}
