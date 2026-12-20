package shapes

// Sum has a loop. A loop does not stop inlining.
func Sum(xs []int) int {
	total := 0
	for _, x := range xs {
		total += x
	}
	return total
}

// Pinned asks not to be inlined.
//
//go:noinline
func Pinned(w, h int) int { return w * h }

// Report is one line, but it makes a real call.
func Report(w, h int) int { return Pinned(w, h) + 1 }

func Total(w, h int) int { return Sum([]int{w, h}) + Report(w, h) }
