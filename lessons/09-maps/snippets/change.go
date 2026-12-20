package main

import "fmt"

func main() {
	stock := map[string]int{"apple": 3, "pear": 4}

	stock["kiwi"] = 10 // a new key: adds it
	stock["pear"] = 6  // a key that's there: replaces the value
	delete(stock, "apple")

	fmt.Println(stock, "len:", len(stock))
}
