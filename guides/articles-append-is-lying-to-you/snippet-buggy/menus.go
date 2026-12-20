package final

// Plate returns the lunch menu with a main course on the end.
func Plate(lunch []string, main string) []string {
	return append(lunch, main)
}
