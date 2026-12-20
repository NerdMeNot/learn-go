package funcs

import (
	"slices"
	"testing"
)

func TestFib(t *testing.T) {
	next := Fib()
	var got []int
	for range 10 {
		got = append(got, next())
	}
	want := []int{0, 1, 1, 2, 3, 5, 8, 13, 21, 34}
	if !slices.Equal(got, want) {
		t.Errorf("first ten = %v, want %v", got, want)
	}
}

func TestFibSeparate(t *testing.T) {
	a, b := Fib(), Fib()
	a()
	a()
	a()
	if got := b(); got != 0 {
		t.Errorf("a second Fib() started at %d, want 0: the two must not share state", got)
	}
	if got := a(); got != 2 {
		t.Errorf("the first Fib() gave %d on its fourth call, want 2", got)
	}
}
