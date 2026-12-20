package sum

// SumTo adds up the whole numbers from 1 to n: SumTo(4) is 1+2+3+4 = 10.
// For n of 0 or less there is nothing to add, so the answer is 0.
func SumTo(n int) int {
	total := 0
	for i := 1; i <= n; i++ {
		total += i
	}
	return total
}
