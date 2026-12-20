package parse

import "strings"

// Words splits s on spaces.
func Words(s string) []string { return strings.Fields(s) }
