package audio

import (
	"math"
	"testing"
)

func TestEncodeThenSampleIsClose(t *testing.T) {
	for s := -32000; s <= 32000; s += 37 {
		got := Sample(Encode(s))
		// mu-law keeps about 3 significant bits per step, so the error grows with the size of the number.
		if tol := max(70, int(math.Abs(float64(s)))/16); abs(got-s) > tol {
			t.Fatalf("%d came back as %d", s, got)
		}
	}
	if Sample(0xff) != 0 {
		t.Fatalf("0xff should be silence, got %d", Sample(0xff))
	}
}

func TestSilenceIsNotLoud(t *testing.T) {
	if Loud(Silence()) || Level(Silence()) != 0 {
		t.Fatal("a frame of silence is loud")
	}
}

func abs(n int) int { return max(n, -n) }
