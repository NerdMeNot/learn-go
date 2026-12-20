package peak

import (
	"sync"
	"testing"
)

func TestEmpty(t *testing.T) {
	var m Max
	if v, ok := m.Value(); ok {
		t.Errorf("Value() of a new Max = %d, true; want 0, false", v)
	}
}

func TestNegative(t *testing.T) {
	var m Max
	m.Observe(-5)
	m.Observe(-3)
	m.Observe(-9)
	if v, ok := m.Value(); v != -3 || !ok {
		t.Errorf("after -5, -3, -9: Value() = %d, %v; want -3, true", v, ok)
	}
}

func TestConcurrent(t *testing.T) {
	for round := range 200 {
		var m Max
		var wg sync.WaitGroup
		for g := range 8 {
			wg.Go(func() {
				for v := 1000 + g; v >= 0; v -= 8 { // the largest values come first
					m.Observe(int64(v))
				}
			})
		}
		wg.Wait()
		if v, _ := m.Value(); v != 1007 {
			t.Fatalf("round %d: Value() = %d, want 1007", round, v)
		}
	}
}
