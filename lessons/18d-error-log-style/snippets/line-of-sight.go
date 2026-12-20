package main

import (
	"errors"
	"fmt"
)

type Order struct {
	Items []string
	Paid  bool
}

// shipNested puts the work in the innermost block and the failures far below it.
func shipNested(o *Order) error {
	if o != nil {
		if len(o.Items) > 0 {
			if o.Paid {
				return nil
			} else {
				return errors.New("ship: not paid")
			}
		} else {
			return errors.New("ship: no items")
		}
	} else {
		return errors.New("ship: no order")
	}
}

// ship returns early on each failure; the normal path stays at the left margin.
func ship(o *Order) error {
	if o == nil {
		return errors.New("ship: no order")
	}
	if len(o.Items) == 0 {
		return errors.New("ship: no items")
	}
	if !o.Paid {
		return errors.New("ship: not paid")
	}
	return nil
}

func main() {
	orders := []*Order{nil, {}, {Items: []string{"book"}}, {Items: []string{"book", "pen"}, Paid: true}}
	for _, o := range orders {
		fmt.Println("nested:", shipNested(o), "| early:", ship(o))
	}
}
