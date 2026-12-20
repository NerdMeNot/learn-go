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
	fmt.Println("average:", Average(items))
}
