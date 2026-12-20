// An average of nothing is NaN, and NewFromFloat refuses it.
package main

import (
	"fmt"

	"github.com/shopspring/decimal"
)

func average(xs []float64) float64 {
	var sum float64
	for _, x := range xs {
		sum += x
	}
	return sum / float64(len(xs))
}

func main() {
	fmt.Println("average of nothing:", average(nil))

	defer func() {
		fmt.Println("recovered:", recover())
	}()
	fmt.Println(decimal.NewFromFloat(average(nil)))
}
