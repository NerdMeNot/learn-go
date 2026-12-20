package example

import (
	"example/shapes"
	"testing"
)

func TestAreas(t *testing.T) {
	if shapes.Known() != 4 || shapes.Total([]shapes.Shape{shapes.Square{Side: 3}, shapes.Circle{R: 1}}) != 9+3.14159 {
		t.Error("wrong area")
	}
}
