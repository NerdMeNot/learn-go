package main

import "fmt"

func uint32le(b []byte) uint32 {
	_ = b[3] // one check up front: a short slice panics here, before any byte is read
	return uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24
}

func main() {
	fmt.Println(uint32le([]byte{1, 2, 0, 0}))
	fmt.Println(uint32le([]byte{1, 2}))
}
