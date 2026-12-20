package main

import "fmt"

func main() {
	stock := map[string]int{"apple": 3, "pear": 4}
	fmt.Println("pears:", stock["pear"])
	fmt.Println(stock, "len:", len(stock))
}
