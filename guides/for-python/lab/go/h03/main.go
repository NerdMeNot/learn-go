package main

import "fmt"

type Index struct {
	words map[string]int
}

func main() {
	ages := map[string]int{"ana": 31}
	fmt.Println(ages["bob"]) // no KeyError: a missing key reads as 0

	var idx Index // idx.words is a nil map
	fmt.Println(len(idx.words), idx.words["go"])
	idx.words["go"] = 1
	fmt.Println(idx.words)
}
