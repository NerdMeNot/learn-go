package main

import "fmt"

func main() {
	var stock map[string]int // declared, never made: nil
	fmt.Println("pears:", stock["pear"], "len:", len(stock))
	delete(stock, "pear") // deleting from a nil map is fine too
	stock["pear"] = 4
	fmt.Println("not reached")
}
