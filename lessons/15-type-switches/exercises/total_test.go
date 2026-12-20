package total

import "testing"

func TestTotal(t *testing.T) {
	got, err := Total([]any{1, int64(2), 0.5})
	if err != nil || got != 3.5 {
		t.Fatalf("Total(1, int64(2), 0.5) = %v, %v; want 3.5, nil", got, err)
	}
}

func TestEmpty(t *testing.T) {
	got, err := Total(nil)
	if err != nil || got != 0 {
		t.Fatalf("Total(nil) = %v, %v; want 0, nil", got, err)
	}
}

func TestNotANumber(t *testing.T) {
	cases := []struct {
		values []any
		want   string
	}{
		{[]any{1, "2"}, "cannot add string"},
		{[]any{1, nil}, "cannot add <nil>"},
		{[]any{int32(1)}, "cannot add int32"},
	}
	for _, c := range cases {
		_, err := Total(c.values)
		if err == nil || err.Error() != c.want {
			t.Errorf("Total(%v) error = %v, want %q", c.values, err, c.want)
		}
	}
}
