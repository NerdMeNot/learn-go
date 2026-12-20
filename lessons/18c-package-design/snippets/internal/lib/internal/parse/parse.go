// Package parse is internal to example.com/lib.
package parse

import "strings"

// Clean trims spaces.
func Clean(s string) string { return strings.TrimSpace(s) }
