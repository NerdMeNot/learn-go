package list

// Plus glues the names into one line with +=.
func Plus(names []string) string {
	line := ""
	for _, name := range names {
		line += name + ", "
	}
	return line
}
