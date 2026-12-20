package main

import (
	"fmt"
	"unsafe"
)

type Parcel struct {
	Fragile bool
	Weight  int64
	Express bool
}

// The same three fields, the big one first.
type PackedParcel struct {
	Weight  int64
	Fragile bool
	Express bool
}

func main() {
	fmt.Println("Parcel:      ", unsafe.Sizeof(Parcel{}), "bytes")
	fmt.Println("PackedParcel:", unsafe.Sizeof(PackedParcel{}), "bytes")
	const million = 1_000_000
	fmt.Println("a million of each:", million*unsafe.Sizeof(Parcel{}), "and", million*unsafe.Sizeof(PackedParcel{}))
}
