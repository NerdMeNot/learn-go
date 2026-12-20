// Five small things, run against v1.1.0 and against the code on master.
package main

import (
	"fmt"
	"math/big"

	"github.com/dustin/go-humanize"
)

func tryFormat(format string, n float64) (s string) {
	defer func() {
		if r := recover(); r != nil {
			s = fmt.Sprint("panic: ", r)
		}
	}()
	return humanize.FormatFloat(format, n)
}

func main() {
	fmt.Println("Bytes(999999):   ", humanize.Bytes(999999))
	fmt.Println("Ordinal(-1):     ", humanize.Ordinal(-1))

	balance := big.NewFloat(-1234567.5)
	fmt.Println("BigCommaf:       ", humanize.BigCommaf(balance))
	fmt.Println("the balance now: ", balance)

	fmt.Println("ten decimals:    ", tryFormat("#,###.##########", 1.5))
	fmt.Println("a bad format:    ", tryFormat("x", 1.5))
}
