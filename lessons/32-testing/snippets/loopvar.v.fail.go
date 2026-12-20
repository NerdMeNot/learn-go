package double

// Double is wrong for 2, on purpose: one of the three cases below must fail.
func Double(n int) int {
	if n == 2 {
		return 5
	}
	return n * 2
}
