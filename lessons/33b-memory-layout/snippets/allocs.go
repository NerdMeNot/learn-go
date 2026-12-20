package main

import (
	"fmt"
	"testing"
)

type Parcel struct {
	Weight           int64
	Fragile, Express bool
}

const million = 1_000_000

var byValue []Parcel    // a million parcels
var byPointer []*Parcel // a million addresses of parcels

func main() {
	values := testing.AllocsPerRun(1, func() {
		byValue = make([]Parcel, million)
	})
	pointers := testing.AllocsPerRun(1, func() {
		byPointer = make([]*Parcel, million)
		for i := range byPointer {
			byPointer[i] = &Parcel{}
		}
	})
	fmt.Printf("[]Parcel:  %.0f allocations\n", values)
	fmt.Printf("[]*Parcel: %.0f allocations\n", pointers)
}
