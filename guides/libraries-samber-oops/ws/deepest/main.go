package main

import (
	"fmt"

	"github.com/samber/oops"
)

func main() {
	inner := oops.
		In("db").
		Code("db_timeout").
		With("table", "orders", "attempt", 1).
		Errorf("query timed out")

	outer := oops.
		In("billing").
		Code("charge_failed").
		With("attempt", 3, "customer", "c-7").
		Wrap(inner)

	oe, _ := oops.AsOops(outer)
	fmt.Println("domain: ", oe.Domain())
	fmt.Println("code:   ", oe.Code())
	fmt.Println("context:", oe.Context())

	fmt.Println()
	for i, layer := range oe.Layers() {
		fmt.Printf("layer %d: domain=%s code=%v attempt=%v\n",
			i, layer.Domain, layer.Code, layer.Context["attempt"])
	}
}
