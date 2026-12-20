package signup

import "testing"

func TestValidNames(t *testing.T) {
	for _, name := range []string{"Ana", "Zoë", "a"} {
		if err := Validate(name); err != nil {
			t.Errorf("Validate(%q) = %v (type %T), want a nil error", name, err, err)
		}
	}
}

func TestBadNames(t *testing.T) {
	cases := map[string]string{
		"":                          "bad name: empty",
		"Bartholomew Montgomery Jr": "bad name: 25 bytes, the limit is 20",
	}
	for name, want := range cases {
		err := Validate(name)
		if err == nil {
			t.Errorf("Validate(%q) = nil, want %q", name, want)
			continue
		}
		if err.Error() != want {
			t.Errorf("Validate(%q) = %q, want %q", name, err.Error(), want)
		}
	}
}
