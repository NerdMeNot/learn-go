package shop_test // black-box: a separate package that imports shop like any user

import (
	"fmt"
	"testing"

	"example.com/shop"
)

func TestTotal(t *testing.T) {
	if got := shop.Total([]int{1000, 500}, "TEN"); got != 1350 {
		t.Errorf(`Total([1000 500], "TEN") = %d, want 1350`, got)
	}
}

func ExampleTotal() {
	fmt.Println(shop.Total([]int{250, 250}, "HALF"))
	// Output: 250
}
