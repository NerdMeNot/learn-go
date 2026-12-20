package stats

import "testing"

func TestMean(t *testing.T) {
	if got, ok := Mean([]float64{1, 2, 3}); !ok || got != 2 {
		t.Errorf("Mean(1, 2, 3) = %v, %v; want 2, true", got, ok)
	}
	if _, ok := Mean(nil); ok {
		t.Error("Mean(nil) reported a mean")
	}
}
