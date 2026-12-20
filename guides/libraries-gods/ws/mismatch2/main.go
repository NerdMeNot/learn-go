package main

import (
	"fmt"

	"github.com/emirpasic/gods/v2/maps/treemap"
)

func main() {
	ages := treemap.New[int, string]()
	ages.Put(30, "Ada")
	ages.Put("forty", "Grace")
	fmt.Println(ages.Size())
}
