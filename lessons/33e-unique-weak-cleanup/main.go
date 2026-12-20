package main

import (
	"fmt"
	"runtime"
	"strings"
	"unique"
	"unsafe"
)

type Event struct {
	ID      int
	Country string
}

type InternedEvent struct {
	ID      int
	Country unique.Handle[string] // one shared copy per distinct value
}

var countries = []string{"Germany", "Netherlands", "United Kingdom"}

// heapMiB is the live heap after a full collection, in MiB.
func heapMiB() float64 {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return float64(m.HeapAlloc) / (1 << 20)
}

func main() {
	const n = 1_000_000
	base := heapMiB()
	plain := make([]Event, n)
	for i := range plain {
		// strings.Clone makes a fresh copy, as a parser reading a file would.
		plain[i] = Event{i, strings.Clone(countries[i%3])}
	}
	plainMiB := heapMiB() - base
	copies := map[*byte]bool{}
	for _, e := range plain {
		copies[unsafe.StringData(e.Country)] = true
	}
	fmt.Println("string copies, plain:   ", len(copies))
	plain = nil

	base = heapMiB()
	interned := make([]InternedEvent, n)
	for i := range interned {
		interned[i] = InternedEvent{i, unique.Make(strings.Clone(countries[i%3]))}
	}
	internedMiB := heapMiB() - base
	copies = map[*byte]bool{}
	for _, e := range interned {
		copies[unsafe.StringData(e.Country.Value())] = true
	}
	fmt.Println("string copies, interned:", len(copies))
	fmt.Printf("heap for a million events: plain %.0f MiB, interned %.0f MiB\n", plainMiB, internedMiB)
	fmt.Println("same country, same handle:", interned[0].Country == interned[3].Country)
	runtime.KeepAlive(interned)
}
