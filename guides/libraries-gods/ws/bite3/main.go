package main

import (
	"cmp"
	"fmt"

	"github.com/emirpasic/gods/lists/arraylist"
	"github.com/emirpasic/gods/utils"
	arraylist2 "github.com/emirpasic/gods/v2/lists/arraylist"
)

func main() {
	typed := arraylist2.New[int]()
	if err := typed.FromJSON([]byte(`[3, 1, 2]`)); err != nil {
		fmt.Println(err)
		return
	}
	first, _ := typed.Get(0)
	fmt.Printf("v2: %v is a %T\n", first, first)
	typed.Sort(cmp.Compare[int])
	fmt.Println("v2 sorted:", typed.Values())

	list := arraylist.New()
	if err := list.FromJSON([]byte(`[3, 1, 2]`)); err != nil {
		fmt.Println(err)
		return
	}
	v, _ := list.Get(0)
	fmt.Printf("v1: %v is a %T\n", v, v)
	list.Sort(utils.IntComparator)
	fmt.Println("v1 sorted:", list.Values())
}
