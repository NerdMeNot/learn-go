package main

import (
	"fmt"

	"github.com/emirpasic/gods/maps/treemap"
)

func main() {
	ages := treemap.NewWithIntComparator()
	ages.Put(30, "Ada")
	fmt.Println("stored 30")
	ages.Put("forty", "Grace")
	fmt.Println("stored forty")
}
