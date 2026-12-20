package main

import (
	"fmt"

	"example/shop" // the module's name, then the folder
)

func main() {
	o := shop.Order{ID: 1}
	o.Add(30)
	o.Add(12)
	fmt.Println("order", o.ID, "total:", o.Total())
}
