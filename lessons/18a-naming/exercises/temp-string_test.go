package temp

import (
	"fmt"
	"testing"
)

func TestPrintln(t *testing.T) {
	got := fmt.Sprintln("now:", Temp{Celsius: 21.5})
	if want := "now: 21.5°C\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestNegativeAndZero(t *testing.T) {
	for _, c := range []struct {
		in   Temp
		want string
	}{
		{Temp{Celsius: -3}, "-3.0°C"},
		{Temp{}, "0.0°C"},
	} {
		if got := fmt.Sprint(c.in); got != c.want {
			t.Errorf("fmt.Sprint(%#v) = %q, want %q", c.in, got, c.want)
		}
	}
}

// fmt uses String for values inside a slice and through a pointer too.
func TestSliceAndPointer(t *testing.T) {
	ts := []Temp{{Celsius: 1}, {Celsius: 2.5}}
	if got, want := fmt.Sprint(ts), "[1.0°C 2.5°C]"; got != want {
		t.Errorf("slice: got %q, want %q", got, want)
	}
	if got, want := fmt.Sprint(&ts[0]), "1.0°C"; got != want {
		t.Errorf("pointer: got %q, want %q", got, want)
	}
}
