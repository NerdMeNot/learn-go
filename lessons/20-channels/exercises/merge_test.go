package merge

import (
	"slices"
	"testing"
	"time"
)

func source(values ...int) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for _, v := range values {
			ch <- v
		}
	}()
	return ch
}

func collect(t *testing.T, ch <-chan int) []int {
	t.Helper()
	var got []int
	timeout := time.After(time.Second)
	for {
		select {
		case v, ok := <-ch:
			if !ok {
				slices.Sort(got)
				return got
			}
			got = append(got, v)
		case <-timeout:
			t.Fatalf("after %v the output was still open: close it once every input is drained", got)
		}
	}
}

func TestMerge(t *testing.T) {
	got := collect(t, Merge(source(1, 2, 3), source(10, 20), source(100)))
	want := []int{1, 2, 3, 10, 20, 100}
	if !slices.Equal(got, want) {
		t.Errorf("got %v; want %v (sorted)", got, want)
	}
}

func TestMergeOneInput(t *testing.T) {
	if got := collect(t, Merge(source(5, 0, 5))); !slices.Equal(got, []int{0, 5, 5}) {
		t.Errorf("got %v; want [0 5 5]: zeros and repeats are real values", got)
	}
}

func TestMergeNoInputs(t *testing.T) {
	if got := collect(t, Merge()); len(got) != 0 {
		t.Errorf("Merge() delivered %v; want a closed, empty channel", got)
	}
}

func TestMergeEmptyInputs(t *testing.T) {
	if got := collect(t, Merge(source(), source())); len(got) != 0 {
		t.Errorf("got %v; want nothing", got)
	}
}
