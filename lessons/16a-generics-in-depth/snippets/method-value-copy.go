package main

import "fmt"

type Invoice struct {
	ID   string
	Paid bool
}

func (i Invoice) Status() string {
	if i.Paid {
		return i.ID + ": paid"
	}
	return i.ID + ": due"
}

func main() {
	inv := Invoice{ID: "INV-1"}
	status := inv.Status // a method value: inv is copied here, now
	inv.Paid = true
	fmt.Println("method value:", status())
	fmt.Println("direct call: ", inv.Status())
}
