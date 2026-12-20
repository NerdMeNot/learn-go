package cache // benchmarks: the numbers change with the machine and the run

import (
	"sync"
	"sync/atomic"
	"testing"
)

const keys = 1000

// Case 1 in the sync.Map documentation: every key written once, then read many times.
func BenchmarkReadMostly(b *testing.B) {
	b.Run("sync.Map", func(b *testing.B) {
		var m sync.Map
		for k := range keys {
			m.Store(k, k)
		}
		b.RunParallel(func(pb *testing.PB) {
			k := 0
			for pb.Next() {
				m.Load(k % keys)
				k++
			}
		})
	})
	b.Run("RWMutex+map", func(b *testing.B) {
		m := NewRWMap()
		for k := range keys {
			m.Store(k, k)
		}
		b.RunParallel(func(pb *testing.PB) {
			k := 0
			for pb.Next() {
				m.Load(k % keys)
				k++
			}
		})
	})
}

// Case 2: each goroutine reads and writes its own set of keys.
func BenchmarkDisjointWrites(b *testing.B) {
	b.Run("sync.Map", func(b *testing.B) {
		var m sync.Map
		var id atomic.Int64
		b.RunParallel(func(pb *testing.PB) {
			base, k := int(id.Add(1))*keys, 0
			for pb.Next() {
				m.Store(base+k%keys, k)
				k++
			}
		})
	})
	b.Run("RWMutex+map", func(b *testing.B) {
		m := NewRWMap()
		var id atomic.Int64
		b.RunParallel(func(pb *testing.PB) {
			base, k := int(id.Add(1))*keys, 0
			for pb.Next() {
				m.Store(base+k%keys, k)
				k++
			}
		})
	})
}

// Neither case: every goroutine writes the same few keys.
func BenchmarkSharedWrites(b *testing.B) {
	b.Run("sync.Map", func(b *testing.B) {
		var m sync.Map
		b.RunParallel(func(pb *testing.PB) {
			k := 0
			for pb.Next() {
				m.Store(k%8, k)
				k++
			}
		})
	})
	b.Run("RWMutex+map", func(b *testing.B) {
		m := NewRWMap()
		b.RunParallel(func(pb *testing.PB) {
			k := 0
			for pb.Next() {
				m.Store(k%8, k)
				k++
			}
		})
	})
}
