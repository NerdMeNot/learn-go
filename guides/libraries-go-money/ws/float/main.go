// NewFromFloat cuts off what doesn't fit, and 20% VAT done with floats.
package main

import (
	"fmt"

	"github.com/Rhymond/go-money"
)

func main() {
	for _, f := range []float64{19.99, 0.29, 4.35} {
		m := money.NewFromFloat(f, money.GBP)
		fmt.Printf("NewFromFloat(%v): %d pence, %s\n", f, m.Amount(), m.Display())
	}

	// 19.99 plus 20% VAT is 23.988, which should round to 23.99.
	price := money.New(1999, money.GBP)
	viaFloat := money.NewFromFloat(price.AsMajorUnits()*1.2, money.GBP)
	fmt.Println("via floats:       ", viaFloat.Display())

	// The same sum in whole pence, with the rounding written out.
	rounded := money.New((price.Amount()*120+50)/100, money.GBP)
	fmt.Println("whole pence:      ", rounded.Display())
}
