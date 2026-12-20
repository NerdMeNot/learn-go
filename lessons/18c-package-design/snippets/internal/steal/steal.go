// Package steal reaches into another module's internal package.
package steal

import "example.com/lib/internal/parse"

// Clean borrows the library's helper.
func Clean(s string) string { return parse.Clean(s) }
