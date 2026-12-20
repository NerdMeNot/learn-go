package wire

import "testing"

func TestSumWords(t *testing.T) {
	cases := []struct {
		name string
		in   []byte
		want uint32
	}{
		{"empty", nil, 0},
		{"one word", []byte{1, 0, 0, 0}, 1},
		{"little-endian", []byte{0, 1, 0, 0}, 256},
		{"two words", []byte{1, 0, 0, 0, 2, 0, 0, 0}, 3},
		{"leftover bytes ignored", []byte{5, 0, 0, 0, 9, 9, 9}, 5},
		{"shorter than a word", []byte{7, 7}, 0},
		{"wraps around", []byte{0xff, 0xff, 0xff, 0xff, 2, 0, 0, 0}, 1},
	}
	for _, c := range cases {
		if got := SumWords(c.in); got != c.want {
			t.Errorf("%s: SumWords(%v) = %d, want %d", c.name, c.in, got, c.want)
		}
	}
}
