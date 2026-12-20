package ids

import (
	"strconv"
	"strings"
	"testing"
)

func TestJoinIDs(t *testing.T) {
	cases := []struct {
		ids  []int
		want string
	}{
		{nil, ""},
		{[]int{7}, "7"},
		{[]int{1001, 1002, 1003}, "1001,1002,1003"},
		{[]int{-5, 0, 5}, "-5,0,5"},
	}
	for _, c := range cases {
		if got := JoinIDs(c.ids); got != c.want {
			t.Errorf("JoinIDs(%v) = %q, want %q", c.ids, got, c.want)
		}
	}
}

func TestJoinIDsLong(t *testing.T) {
	ids := make([]int, 500)
	parts := make([]string, 500)
	for i := range ids {
		ids[i] = 100000 + i
		parts[i] = strconv.Itoa(ids[i])
	}
	if got, want := JoinIDs(ids), strings.Join(parts, ","); got != want {
		t.Errorf("JoinIDs of 500 ids: got %d bytes, want %d", len(got), len(want))
	}
}

func TestJoinIDsAllocs(t *testing.T) {
	ids := []int{1001, 1002, 1003, 1004, 1005, 1006, 1007, 1008}
	if n := testing.AllocsPerRun(100, func() { JoinIDs(ids) }); n > 1 {
		t.Errorf("JoinIDs made %v allocations per call, want at most 1", n)
	}
	if n := testing.AllocsPerRun(100, func() { JoinIDs(nil) }); n != 0 {
		t.Errorf("JoinIDs(nil) made %v allocations, want 0", n)
	}
}
