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

func main() {
	var p Parcel
	fmt.Println("Fragile starts at byte", unsafe.Offsetof(p.Fragile))
	fmt.Println("Weight starts at byte ", unsafe.Offsetof(p.Weight))
	fmt.Println("Express starts at byte", unsafe.Offsetof(p.Express))
	fmt.Println("the whole parcel:     ", unsafe.Sizeof(p), "bytes")
}
