package age

import (
	"errors"
	"strconv"
	"strings"
	"testing"
)

func TestParseAgeOK(t *testing.T) {
	for in, want := range map[string]int{"42": 42, "0": 0, "150": 150} {
		got, err := ParseAge(in)
		if err != nil || got != want {
			t.Errorf("ParseAge(%q) = %d, %v; want %d, nil", in, got, err, want)
		}
	}
}

func TestParseAgeSentinels(t *testing.T) {
	cases := []struct {
		in   string
		want error
	}{
		{"-3", ErrNegative},
		{"151", ErrTooOld},
	}
	for _, c := range cases {
		_, err := ParseAge(c.in)
		if !errors.Is(err, c.want) {
			t.Errorf("ParseAge(%q): errors.Is(err, %v) is false; err = %v", c.in, c.want, err)
		}
		if err != nil && !strings.HasPrefix(err.Error(), `age "`+c.in+`": `) {
			t.Errorf("ParseAge(%q): message %q should start with the input", c.in, err)
		}
	}
}

func TestParseAgeNotANumber(t *testing.T) {
	for _, in := range []string{"forty", "", "4 2"} {
		_, err := ParseAge(in)
		var ne *strconv.NumError
		if !errors.As(err, &ne) {
			t.Errorf("ParseAge(%q): want strconv's *NumError wrapped with %%w, got %v", in, err)
		}
		if errors.Is(err, ErrNegative) || errors.Is(err, ErrTooOld) {
			t.Errorf("ParseAge(%q): a syntax error is neither negative nor too old", in)
		}
	}
}
