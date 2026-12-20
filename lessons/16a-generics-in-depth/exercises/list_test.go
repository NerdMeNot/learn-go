package generic

import (
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestChain(t *testing.T) {
	words := List[string]{"go", "generic", "methods", "in", "1.27"}
	got := words.Filter(func(w string) bool { return len(w) > 2 }).
		Map(func(w string) int { return len(w) }).
		Fold(0, func(sum, n int) int { return sum + n })
	if got != 18 {
		t.Errorf("total length of words longer than 2: got %d, want 18", got)
	}
}

func TestMapChangesType(t *testing.T) {
	var got List[string] = List[int]{1, 20, 300}.Map(strconv.Itoa)
	if want := (List[string]{"1", "20", "300"}); !slices.Equal(got, want) {
		t.Errorf("Map(strconv.Itoa): got %q, want %q", got, want)
	}
}

func TestFoldIntoAnotherType(t *testing.T) {
	got := List[int]{1, 2, 3}.Fold("", func(acc string, n int) string { return acc + strconv.Itoa(n) })
	if got != "123" {
		t.Errorf("Fold into a string, left to right: got %q, want \"123\"", got)
	}
}

func TestEmptyAndNil(t *testing.T) {
	var none List[string]
	if got := none.Map(strings.ToUpper); got == nil || len(got) != 0 {
		t.Errorf("Map on a nil List: got %#v, want an empty, non-nil List", got)
	}
	if got := (List[int]{1, 3}).Filter(func(n int) bool { return n%2 == 0 }); got == nil || len(got) != 0 {
		t.Errorf("Filter keeping nothing: got %#v, want an empty, non-nil List", got)
	}
	if got := none.Fold(42, func(a int, _ string) int { return a + 1 }); got != 42 {
		t.Errorf("Fold on an empty List: got %d, want the initial value 42", got)
	}
}
