package example

import (
	"example/points"
	"testing"
)

func TestSum(t *testing.T) {
	if got := points.Sum(); got != 10 {
		t.Errorf("Sum() = %d", got)
	}
}
