package share

import "testing"

func TestShare(t *testing.T) {
	cases := []struct{ total, people, each, left int }{
		{17, 5, 3, 2},
		{10, 2, 5, 0},
		{3, 7, 0, 3},
		{17, 0, 0, 17},
	}
	for _, c := range cases {
		each, left := Share(c.total, c.people)
		if each != c.each || left != c.left {
			t.Errorf("Share(%d, %d) = %d, %d; want %d, %d", c.total, c.people, each, left, c.each, c.left)
		}
	}
}
