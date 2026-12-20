// Package list is the list of people who asked us to stop emailing them.
package list

import (
	"fmt"
	"runtime/debug"
)

// size is how many addresses are on it. They're made up, but the memory they take is real.
const size = 930_000

// Load builds the list. It stays in memory for as long as the service runs.
func Load() map[string]bool {
	m := make(map[string]bool, size)
	for i := range size {
		m[fmt.Sprintf("user%d@example.com", i*7)] = true
	}
	debug.FreeOSMemory() // give back whatever building it needed
	return m
}
