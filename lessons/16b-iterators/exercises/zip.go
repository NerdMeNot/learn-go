package zip

import "iter"

// Zip returns an iterator over pairs (a, b), one from each sequence, stopping
// at the end of the shorter one. Use iter.Pull for one side, and make sure the
// pulled side is stopped however the loop ends.
func Zip[A, B any](as iter.Seq[A], bs iter.Seq[B]) iter.Seq2[A, B] {
	panic("TODO: pull from bs with iter.Pull, range over as, and defer stop()")
}
