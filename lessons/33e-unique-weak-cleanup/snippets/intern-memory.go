package main

import (
	"fmt"
	"runtime"
	"strings"
	"unique"
)

const million = 1_000_000

var countries = []string{"Germany", "Netherlands", "United Kingdom"}

var asStrings []string
var asHandles []unique.Handle[string]

// inUseMiB collects the garbage and says how much memory is left.
func inUseMiB() uint64 {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapAlloc >> 20
}

func main() {
	asStrings = make([]string, million)
	for i := range asStrings {
		// Clone makes a fresh copy, as a program reading a file would.
		asStrings[i] = strings.Clone(countries[i%3])
	}
	fmt.Println("a million strings:", inUseMiB(), "MiB in use")
	asStrings = nil

	asHandles = make([]unique.Handle[string], million)
	for i := range asHandles {
		asHandles[i] = unique.Make(strings.Clone(countries[i%3]))
	}
	fmt.Println("a million handles:", inUseMiB(), "MiB in use")
}
