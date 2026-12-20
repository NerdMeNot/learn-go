package shapes

import (
	"math"
	"testing"
)

func TestArea(t *testing.T) {
	if got := (Rect{W: 3, H: 4}).Area(); got != 12 {
		t.Errorf("Rect{3, 4}.Area() = %v, want 12", got)
	}
	if got := (Circle{R: 2}).Area(); math.Abs(got-4*math.Pi) > 1e-9 {
		t.Errorf("Circle{2}.Area() = %v, want %v", got, 4*math.Pi)
	}
}

func TestLargest(t *testing.T) {
	shapes := []Shape{Rect{W: 1, H: 1}, Circle{R: 2}, Rect{W: 3, H: 4}}
	got, ok := Largest(shapes)
	if !ok || got != (Circle{R: 2}) {
		t.Fatalf("Largest = %v, %v; want {2}, true (area 12.57 beats 12)", got, ok)
	}
}

func TestLargestEmpty(t *testing.T) {
	got, ok := Largest(nil)
	if ok || got != nil {
		t.Fatalf("Largest(nil) = %v, %v; want <nil>, false", got, ok)
	}
}
