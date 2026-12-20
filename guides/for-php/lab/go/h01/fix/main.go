package main

import (
	"fmt"
	"strconv"
)

func main() {
	qty := "10"
	n, err := strconv.Atoi(qty) // say which conversion, and handle its failure
	if err != nil {
		fmt.Println("bad quantity:", err)
		return
	}
	fmt.Println(n + 5)

	if n != 0 { // say what "true" means
		fmt.Println("has a quantity")
	}
	zero := "0"
	if zero != "" {
		fmt.Println(`"0" is a non-empty string`)
	}
}
