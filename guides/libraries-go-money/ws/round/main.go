// What Round does to some amounts in pence.
package main

import (
	"fmt"

	"github.com/Rhymond/go-money"
)

func main() {
	for _, pence := range []int64{1999, 1949, 151, 150, 149, 50, 5, -150} {
		m := money.New(pence, money.GBP)
		fmt.Printf("%8s -> %s\n", m.Display(), m.Round().Display())
	}
}
