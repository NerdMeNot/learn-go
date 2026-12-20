package main

import "fmt"

func main() {
	items := []Item{
		{Name: "apple", Stock: 3},
		{Name: "pear", Stock: 0},
		{Name: "plum", Stock: 7},
	}

	for _, it := range items {
		fmt.Println(it)
	}
	fmt.Println("total:", Total(items))

	Restock(items, 10)

	for _, it := range items {
		fmt.Println(it)
	}
	fmt.Println("total:", Total(items))
}
