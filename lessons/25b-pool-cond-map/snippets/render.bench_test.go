package render // benchmarks: the numbers change with the machine and the run

import "testing"

func BenchmarkNew(b *testing.B) {
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			Render(7)
		}
	})
}

func BenchmarkPooled(b *testing.B) {
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			RenderPooled(7)
		}
	})
}
