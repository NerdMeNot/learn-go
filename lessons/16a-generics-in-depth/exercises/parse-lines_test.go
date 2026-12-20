package generic

import (
	"net/netip"
	"strconv"
	"strings"
	"testing"
)

func TestAddresses(t *testing.T) {
	got, err := ParseLines[netip.Addr]("10.0.0.1\n\n  ::1  \n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 2 || got[0].String() != "10.0.0.1" || got[1].String() != "::1" {
		t.Errorf("got %v, want [10.0.0.1 ::1] (blank lines skipped, spaces trimmed)", got)
	}
}

// Celsius parses itself, so it can be a ParseLines type argument.
type Celsius float64

func (c *Celsius) UnmarshalText(b []byte) error {
	v, err := strconv.ParseFloat(strings.TrimSuffix(string(b), "C"), 64)
	*c = Celsius(v)
	return err
}

func TestOwnType(t *testing.T) {
	got, err := ParseLines[Celsius]("21.5C\n-3C")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 2 || got[0] != 21.5 || got[1] != -3 {
		t.Errorf("got %v, want [21.5 -3]", got)
	}
}

func TestErrorNamesTheLine(t *testing.T) {
	_, err := ParseLines[netip.Addr]("10.0.0.1\n10.0.0.300\n")
	if err == nil || !strings.HasPrefix(err.Error(), "line 2: ") {
		t.Errorf("got error %v, want one starting with \"line 2: \"", err)
	}
}

func TestEmptyText(t *testing.T) {
	got, err := ParseLines[Celsius]("")
	if err != nil || got == nil || len(got) != 0 {
		t.Errorf("empty text: got %#v, %v; want an empty, non-nil slice and no error", got, err)
	}
}
