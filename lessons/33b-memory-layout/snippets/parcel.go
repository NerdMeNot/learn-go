package main

import (
	"fmt"
	"unsafe"
)

type Parcel struct {
	Fragile bool  // 1 byte
	Weight  int64 // 8 bytes
	Express bool  // 1 byte
}

func main() {
	var p Parcel
	fmt.Println("one parcel:", unsafe.Sizeof(p), "bytes")
}
