// Bitmap.And changes the bitmap you call it on. roaring.And returns a new one.
package main

import (
	"fmt"

	"github.com/RoaringBitmap/roaring/v2"
)

func main() {
	premium := roaring.BitmapOf(3, 5, 8, 13, 21, 34)
	active := roaring.BitmapOf(1, 2, 3, 5, 8, 100)

	// The newsletter goes to premium customers who are active.
	newsletter := premium.Clone()
	newsletter.And(active)
	fmt.Println("newsletter:      ", newsletter)

	// But this is the same call, on premium itself.
	premium.And(active)
	fmt.Println("premium now:     ", premium)

	// Tomorrow's billing run asks for every premium customer.
	fmt.Println("billing run:     ", premium.GetCardinality(), "customers")
	fmt.Println("is 21 premium?   ", premium.Contains(21))
}
