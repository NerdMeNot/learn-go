package main

import (
	"fmt"
	"unsafe"
)

type Loose struct {
	A bool
	B int64
	C bool
}

type Tight struct {
	B int64
	A bool
	C bool
}

func main() {
	fmt.Println("Loose:", unsafe.Sizeof(Loose{}), "bytes")
	fmt.Println("Tight:", unsafe.Sizeof(Tight{}), "bytes")
	fmt.Println("struct{}:", unsafe.Sizeof(struct{}{}), "bytes")

	seen := map[string]struct{}{} // a set: the values take no space
	seen["go"] = struct{}{}
	_, ok := seen["go"]
	fmt.Println("seen go:", ok)
}
