package blog

import "testing"

func TestComments(t *testing.T) {
	tests := []struct {
		n    int
		want string
	}{
		{0, "0 comments"},
		{1, "1 comment"},
		{2, "2 comments"},
	}
	for _, test := range tests {
		if got := Comments(test.n); got != test.want {
			t.Errorf("Comments(%d) = %q, want %q", test.n, got, test.want)
		}
	}
}
