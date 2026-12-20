// Package lib is another module's public API.
package lib

import "example.com/lib/internal/parse"

// Version returns the library's version, using its own internal package.
func Version() string { return parse.Clean(" v1.2.0 ") }
