package main

import (
	"fmt"
	"unsafe"
)

type Parcel struct {
	Fragile bool
	Weight  int64
}

func main() {
	var p Parcel
	fmt.Println(unsafe.Offsetof(p.Weight))
	fmt.Println(unsafe.Offsetof(p)) // an offset needs a field, not a whole value
}
