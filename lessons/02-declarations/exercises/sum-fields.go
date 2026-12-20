package fields

// Sum adds up the numbers in fields. At the first field that is not a whole number it
// stops and returns the total so far together with the error from strconv.Atoi.
// Sum([]string{"10", "x", "5"}) is 10 and an error; no fields give 0 and nil.
func Sum(fields []string) (int, error) {
	panic("TODO: import strconv, loop over fields with strconv.Atoi, and make sure the error you return is the one Atoi gave")
}
