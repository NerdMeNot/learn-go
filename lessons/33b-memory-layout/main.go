package main

import (
	"fmt"
	"unsafe"
)

// The same three fields, in two orders.
type Loose struct {
	Active bool  // 1 byte, then 7 bytes of padding so ID is 8-aligned
	ID     int64 // 8 bytes
	Admin  bool  // 1 byte, then 7 more so the next element is aligned
}

type Tight struct {
	ID     int64 // 8 bytes
	Active bool  // 1 byte
	Admin  bool  // 1 byte, then 6 bytes of padding
}

func main() {
	var l Loose
	fmt.Println("Loose:", unsafe.Sizeof(l), "bytes; ID at offset", unsafe.Offsetof(l.ID))
	var t Tight
	fmt.Println("Tight:", unsafe.Sizeof(t), "bytes; ID at offset", unsafe.Offsetof(t.ID))
	fmt.Println("2^20 of each, MiB:", (1<<20)*unsafe.Sizeof(l)>>20, "vs", (1<<20)*unsafe.Sizeof(t)>>20)
}
