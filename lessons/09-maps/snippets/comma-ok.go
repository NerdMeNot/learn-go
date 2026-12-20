package main

import "fmt"

func main() {
	stock := map[string]int{"apple": 0, "pear": 4}

	// Both print 0: one is in stock at zero, the other is not there at all.
	fmt.Println("apple:", stock["apple"], "kiwi:", stock["kiwi"])

	// The second result says whether the key was there.
	n, ok := stock["apple"]
	fmt.Println("apple:", n, ok)
	n, ok = stock["kiwi"]
	fmt.Println("kiwi:", n, ok)

	// The usual shape: look up and test in one if.
	if n, ok := stock["pear"]; ok {
		fmt.Println("pears in stock:", n)
	}
}
