package main

import "fmt"

func sellOne(stock map[string]int) {
	stock["pear"]--
}

func main() {
	stock := map[string]int{"pear": 4}
	sellOne(stock)
	fmt.Println("after sellOne:", stock)

	backRoom := stock
	backRoom["kiwi"] = 10
	fmt.Println("stock:", stock)
}
