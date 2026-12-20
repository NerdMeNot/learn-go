package main

import "fmt"

func main() {
	item := "coffee"
	cups := 3
	price := 2.50
	paid := true

	fmt.Printf("%T, %T, %T, %T\n", item, cups, price, paid)
}
