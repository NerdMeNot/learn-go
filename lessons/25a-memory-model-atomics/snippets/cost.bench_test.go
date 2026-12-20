package count // benchmarks: the numbers change with the machine and the run

import "testing"

type counter interface{ Inc() }

func bench(b *testing.B, c counter) {
	b.Run("one goroutine", func(b *testing.B) {
		for b.Loop() {
			c.Inc()
		}
	})
	b.Run("all cores", func(b *testing.B) {
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				c.Inc()
			}
		})
	})
}

func BenchmarkAtomic(b *testing.B) { bench(b, &AtomicCounter{}) }
func BenchmarkMutex(b *testing.B)  { bench(b, &MutexCounter{}) }
func BenchmarkCAS(b *testing.B)    { bench(b, &CASCounter{}) }
