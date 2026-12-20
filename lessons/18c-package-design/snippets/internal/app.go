// Package app uses example.com/lib through its public API.
package app

import "example.com/lib"

// LibVersion reports the library's version.
func LibVersion() string { return lib.Version() }
