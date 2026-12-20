// Package needsdeps imports a module that is not downloaded yet.
package needsdeps

import "github.com/dustin/go-humanize"

// Size formats a byte count for people.
func Size(n uint64) string { return humanize.Bytes(n) }
