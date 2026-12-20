package main

import (
	"fmt"
	"runtime"
	"weak"
)

func main() {
	big := new([64]int) // 512 bytes, with an allocation of its own
	small := new(int)   // 8 bytes, pointer-free: may share a 16-byte block with others
	wBig, wSmall := weak.Make(big), weak.Make(small)
	big, small = nil, nil
	runtime.GC()
	fmt.Println("512-byte value collected:", wBig.Value() == nil)
	fmt.Println("8-byte value collected:  ", wSmall.Value() == nil)
}
