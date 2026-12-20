package fields

import "testing"

func TestSum(t *testing.T) {
	cases := []struct {
		fields  []string
		total   int
		wantErr bool
	}{
		{[]string{"10", "20", "5"}, 35, false},
		{nil, 0, false},
		{[]string{"-4", "4"}, 0, false},
		{[]string{"10", "x", "5"}, 10, true},
		{[]string{"x"}, 0, true},
	}
	for _, c := range cases {
		total, err := Sum(c.fields)
		if total != c.total || (err != nil) != c.wantErr {
			t.Errorf("Sum(%q) = %d, %v; want %d and an error: %v", c.fields, total, err, c.total, c.wantErr)
		}
	}
}
