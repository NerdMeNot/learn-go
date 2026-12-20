package example

import (
	"example/shapes"
	"testing"
)

func TestShapes(t *testing.T) {
	fw, fh := shapes.Fit(300, 200, 100, 100)
	got := shapes.Area(3, 2) + shapes.Counted(3, 2) + shapes.Pinned(3, 2) + fw + fh
	if got != 6+6+6+100+66 {
		t.Errorf("got %d", got)
	}
}
