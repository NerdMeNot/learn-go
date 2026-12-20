package main

import "fmt"

type Index struct {
	words map[string]int
}

func NewIndex() *Index {
	return &Index{words: make(map[string]int)}
}

func main() {
	ages := map[string]int{"ana": 31}
	if age, ok := ages["bob"]; ok {
		fmt.Println("bob is", age)
	} else {
		fmt.Println("no bob")
	}

	idx := NewIndex()
	idx.words["go"] = 1
	fmt.Println(idx.words)
}
