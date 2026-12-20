package report

import "strings"

// Words counts the words in s.
func Words(s string) int { return len(strings.Fields(s)) }
