package sizes

import (
	"fmt"
	"testing"
)

func BenchmarkLookup(b *testing.B) {
	for _, n := range []int{4, 16, 64, 1024} {
		s := make([]int, n)
		m := make(map[int]bool, n)
		for i := range n {
			s[i] = i
			m[i] = true
		}
		missing := -1 // the worst case for the slice: scan everything
		b.Run(fmt.Sprintf("slice/n=%d", n), func(b *testing.B) {
			for b.Loop() {
				InSlice(s, missing)
			}
		})
		b.Run(fmt.Sprintf("map/n=%d", n), func(b *testing.B) {
			for b.Loop() {
				InMap(m, missing)
			}
		})
	}
}
