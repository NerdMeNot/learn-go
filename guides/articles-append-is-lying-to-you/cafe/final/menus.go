package final

import "slices"

// Plate returns the lunch menu with a main course on the end.
// It never touches lunch, and no two plates share memory.
func Plate(lunch []string, main string) []string {
	return slices.Concat(lunch, []string{main})
}
