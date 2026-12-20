// Round every fractional penny up, and ask Floor and Ceil to work in place.
package main

import (
	"fmt"
	"runtime/debug"

	"github.com/cockroachdb/apd/v3"
)

func parse(s string) *apd.Decimal {
	d, _, err := apd.NewFromString(s)
	if err != nil {
		panic(err)
	}
	return d
}

func main() {
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, dep := range info.Deps {
			if dep.Path == "github.com/cockroachdb/apd/v3" {
				fmt.Println("apd", dep.Version)
			}
		}
	}

	// Quantize with RoundUp: anything left over after two places goes up a penny.
	up := apd.BaseContext.WithPrecision(12)
	up.Rounding = apd.RoundUp
	for _, s := range []string{"0.012", "0.002", "0.0002"} {
		d := parse(s)
		cond, err := up.Quantize(d, d, -2)
		fmt.Printf("RoundUp  %-7s to 2 places: %-5s flags: [%s] err: %v\n", s, d, cond, err)
	}

	// Ceil and Floor, once with the answer going to a new Decimal and once into the input itself.
	ctx := apd.BaseContext.WithPrecision(12)
	for _, s := range []string{"0.01", "-0.01"} {
		fresh := new(apd.Decimal)
		inPlace := parse(s)
		if s[0] == '-' {
			ctx.Floor(fresh, parse(s))
			ctx.Floor(inPlace, inPlace)
			fmt.Printf("Floor    %-5s to a new Decimal: %-3s in place: %s\n", s, fresh, inPlace)
		} else {
			ctx.Ceil(fresh, parse(s))
			ctx.Ceil(inPlace, inPlace)
			fmt.Printf("Ceil     %-5s to a new Decimal: %-3s in place: %s\n", s, fresh, inPlace)
		}
	}
}
