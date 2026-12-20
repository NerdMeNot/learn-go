package zip

import "iter"

// Zip returns an iterator over pairs (a, b), one from each sequence, stopping
// at the end of the shorter one. Use iter.Pull for one side, and make sure the
// pulled side is stopped however the loop ends.
func Zip[A, B any](as iter.Seq[A], bs iter.Seq[B]) iter.Seq2[A, B] {
	return func(yield func(A, B) bool) {
		next, stop := iter.Pull(bs)
		defer stop()
		for a := range as {
			b, ok := next()
			if !ok || !yield(a, b) {
				return
			}
		}
	}
}
