package fields

import "strconv"

// Sum adds up the numbers in fields. At the first field that is not a whole number it
// stops and returns the total so far together with the error from strconv.Atoi.
// Sum([]string{"10", "x", "5"}) is 10 and an error; no fields give 0 and nil.
func Sum(fields []string) (int, error) {
	total := 0
	for _, f := range fields {
		n, err := strconv.Atoi(f)
		if err != nil {
			return total, err
		}
		total += n
	}
	return total, nil
}
