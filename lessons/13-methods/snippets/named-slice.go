package main

import "fmt"

type Basket []string

func (b *Basket) Add(item string) {
	*b = append(*b, item)
}

func (b Basket) First() string {
	return b[0]
}

func main() {
	var b Basket
	b.Add("apples")
	b.Add("pears")
	fmt.Println(b.First(), len(b), b)
}
