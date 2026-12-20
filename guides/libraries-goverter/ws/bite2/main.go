package main

import (
	"fmt"

	"example.com/gv/bite2/conv"
	"example.com/gv/bite2/conv/generated"
)

func main() {
	cart := conv.Cart{Items: []string{"tea", "milk"}}

	safe := (&generated.SafeImpl{}).Convert(cart)
	safe.Items[0] = "coffee"
	fmt.Printf("%-17s view %v, cart now %v\n", "default:", safe.Items, cart.Items)

	cart = conv.Cart{Items: []string{"tea", "milk"}}

	fast := (&generated.FastImpl{}).Convert(cart)
	fast.Items[0] = "coffee"
	fmt.Printf("%-17s view %v, cart now %v\n", "skipCopySameType:", fast.Items, cart.Items)
}
