package merge

import (
	"slices"
	"testing"
	"time"
)

func send(vals ...int) <-chan int {
	ch := make(chan int)
	go func() {
		for _, v := range vals {
			ch <- v
		}
		close(ch)
	}()
	return ch
}

// collect reads out until it is closed, and fails the test if that takes more than a second.
func collect(t *testing.T, out <-chan int) []int {
	t.Helper()
	var got []int
	deadline := time.After(time.Second)
	for {
		select {
		case v, ok := <-out:
			if !ok {
				slices.Sort(got)
				return got
			}
			got = append(got, v)
		case <-deadline:
			t.Fatalf("out was not closed within a second; got %v so far", got)
		}
	}
}

func TestMergeBoth(t *testing.T) {
	got := collect(t, Merge(send(1, 3, 5), send(2, 4)))
	if want := []int{1, 2, 3, 4, 5}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestMergeOneEmpty(t *testing.T) {
	got := collect(t, Merge(send(), send(7, 8, 9)))
	if want := []int{7, 8, 9}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestMergeBothEmpty(t *testing.T) {
	if got := collect(t, Merge(send(), send())); len(got) != 0 {
		t.Errorf("got %v, want nothing", got)
	}
}

func TestMergeKeepsZeros(t *testing.T) {
	// A closed channel gives zero values forever: they must not leak into the output.
	got := collect(t, Merge(send(0), send(0, 0)))
	if want := []int{0, 0, 0}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
