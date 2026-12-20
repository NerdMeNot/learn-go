package example

import (
	"example/shapes"
	"testing"
)

func TestTotal(t *testing.T) {
	if got := shapes.Total(3, 2); got != 5+7 {
		t.Errorf("Total(3, 2) = %d", got)
	}
}
