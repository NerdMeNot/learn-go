package safe

import (
	"strings"
	"testing"
)

func TestSafeDivide(t *testing.T) {
	cases := []struct{ a, b, want int }{{7, 2, 3}, {-7, 2, -3}, {0, 5, 0}}
	for _, c := range cases {
		got, err := SafeDivide(c.a, c.b)
		if err != nil || got != c.want {
			t.Errorf("SafeDivide(%d, %d) = %d, %v; want %d, nil", c.a, c.b, got, err, c.want)
		}
	}
}

func TestSafeDivideByZero(t *testing.T) {
	got, err := SafeDivide(1, 0)
	if err == nil {
		t.Fatalf("SafeDivide(1, 0) = %d, nil; want an error", got)
	}
	if got != 0 {
		t.Errorf("SafeDivide(1, 0) returned q = %d alongside the error; want 0", got)
	}
	if !strings.Contains(err.Error(), "divide by zero") {
		t.Errorf("error %q should carry the panic's message (integer divide by zero)", err)
	}
}
