package orders

import (
	"strconv"
	"strings"
)

type Line struct {
	SKU string
	Qty int
}

type Order struct {
	ID       int
	Customer string
	Lines    []Line
	Tags     map[string]bool
}

// Parse reads "id;customer;sku:qty,sku:qty;tag,tag".
func Parse(s string) Order {
	parts := strings.Split(s, ";")
	id, _ := strconv.Atoi(parts[0])
	o := Order{ID: id, Customer: parts[1], Tags: map[string]bool{}}
	for _, l := range strings.Split(parts[2], ",") {
		sku, qty, _ := strings.Cut(l, ":")
		n, _ := strconv.Atoi(qty)
		o.Lines = append(o.Lines, Line{sku, n})
	}
	for _, t := range strings.Split(parts[3], ",") {
		o.Tags[t] = true
	}
	return o
}
