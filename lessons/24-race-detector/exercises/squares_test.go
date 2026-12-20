package squares

import (
	"slices"
	"testing"
)

func TestSmall(t *testing.T) {
	got := Squares([]int{1, 2, 3, -4})
	if want := []int{1, 4, 9, 16}; !slices.Equal(got, want) {
		t.Fatalf("Squares = %v, want %v", got, want)
	}
}

func TestEmpty(t *testing.T) {
	if got := Squares(nil); len(got) != 0 {
		t.Fatalf("Squares(nil) = %v, want an empty slice", got)
	}
}

func TestManyKeepOrder(t *testing.T) {
	nums := make([]int, 1000)
	for i := range nums {
		nums[i] = i
	}
	got := Squares(nums)
	if len(got) != 1000 {
		t.Fatalf("got %d results, want 1000 (appending from goroutines loses some)", len(got))
	}
	for i, v := range got {
		if v != i*i {
			t.Fatalf("Squares[%d] = %d, want %d (results must stay in order)", i, v, i*i)
		}
	}
}
