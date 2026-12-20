package main

import (
	"fmt"
	"runtime"
	"runtime/metrics"
)

type Parcel struct { // numbers and bools: no pointers inside
	Weight           int64
	Fragile, Express bool
}

type Labelled struct {
	Weight           int64
	Fragile, Express bool
	Address          string // a string holds a pointer to its text
}

const million = 1_000_000

var byValue []Parcel
var byPointer []*Parcel
var labelled []Labelled

// report collects the garbage, then says how much is still in use
// and how much of that the collector had to look through.
func report(name string) {
	runtime.GC()
	s := []metrics.Sample{{Name: "/gc/heap/live:bytes"}, {Name: "/gc/scan/heap:bytes"}}
	metrics.Read(s)
	fmt.Printf("%-11s in use %2d MB, scanned %2d MB\n", name, mb(s[0]), mb(s[1]))
}

// mb rounds a size in bytes to the nearest million bytes.
func mb(s metrics.Sample) uint64 {
	return (s.Value.Uint64() + million/2) / million
}

func main() {
	byValue = make([]Parcel, million)
	report("[]Parcel")
	byValue = nil

	byPointer = make([]*Parcel, million)
	for i := range byPointer {
		byPointer[i] = &Parcel{}
	}
	report("[]*Parcel")
	byPointer = nil

	labelled = make([]Labelled, million)
	report("[]Labelled")
}
