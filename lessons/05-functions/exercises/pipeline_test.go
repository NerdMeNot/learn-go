package funcs

import (
	"slices"
	"testing"
)

func TestPipeline(t *testing.T) {
	double := func(n int) int { return n * 2 }
	inc := func(n int) int { return n + 1 }

	nums := []int{1, 2, 3}
	if got, want := Pipeline(nums, double, inc), []int{3, 5, 7}; !slices.Equal(got, want) {
		t.Errorf("double then inc = %v, want %v", got, want)
	}
	if got, want := Pipeline(nums, inc, double), []int{4, 6, 8}; !slices.Equal(got, want) {
		t.Errorf("inc then double = %v, want %v (the order matters)", got, want)
	}
	if got, want := Pipeline(nums), []int{1, 2, 3}; !slices.Equal(got, want) {
		t.Errorf("no steps = %v, want %v", got, want)
	}
	if !slices.Equal(nums, []int{1, 2, 3}) {
		t.Errorf("nums changed to %v: Pipeline must return a new slice", nums)
	}
}

func TestPipelineNoCopyShared(t *testing.T) {
	nums := []int{5}
	out := Pipeline(nums)
	out[0] = 99
	if nums[0] != 5 {
		t.Error("with no steps, the result shares nums's storage: return a new slice")
	}
}

func TestPipelineEmpty(t *testing.T) {
	if got := Pipeline(nil, func(n int) int { return n }); len(got) != 0 {
		t.Errorf("Pipeline(nil) = %v, want an empty result", got)
	}
}
