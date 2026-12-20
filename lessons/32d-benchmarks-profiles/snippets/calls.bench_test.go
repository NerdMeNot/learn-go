package calls

import "testing"

var nums = make([]int, 1000)

func BenchmarkSumN(b *testing.B) {
	b.Logf("function called with b.N = %d", b.N)
	for i := 0; i < b.N; i++ {
		Sum(nums)
	}
}

func BenchmarkSumLoop(b *testing.B) {
	b.Logf("function called; b.N is %d before the loop", b.N)
	for b.Loop() {
		Sum(nums)
	}
	b.Logf("after the loop, b.N = %d", b.N)
}
