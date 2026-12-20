package payments

import (
	"maps"
	"strings"
	"testing"
)

func TestTotals(t *testing.T) {
	in := `{"user": "ana", "amount": 1250}
{"user": "bo", "amount": 500}
{"user": "ana", "amount": 9007199254740993}
`
	got, err := Totals(strings.NewReader(in))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := map[string]int64{"ana": 1250 + 9007199254740993, "bo": 500}
	if !maps.Equal(got, want) {
		t.Errorf("Totals = %v, want %v", got, want)
	}
}

func TestTotalsEmpty(t *testing.T) {
	got, err := Totals(strings.NewReader(""))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got == nil {
		t.Fatal("Totals of no payments returned a nil map")
	}
	if len(got) != 0 {
		t.Errorf("Totals of no payments = %v, want an empty map", got)
	}
}

func TestTotalsBadLine(t *testing.T) {
	in := `{"user": "ana", "amount": 100}
{"user": "bo", "amount": }
`
	if _, err := Totals(strings.NewReader(in)); err == nil {
		t.Error("a line that is not JSON gave no error")
	}
}
