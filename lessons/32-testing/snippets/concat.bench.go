package concat

import "strings"

// Plus joins with +=, which copies the string so far on every step.
func Plus(parts []string) string {
	s := ""
	for _, p := range parts {
		s += p
	}
	return s
}

// Builder joins with a strings.Builder, which grows one buffer.
func Builder(parts []string) string {
	var b strings.Builder
	for _, p := range parts {
		b.WriteString(p)
	}
	return b.String()
}
