package main

import (
	"fmt"
	"unsafe"
)

func main() {
	var (
		b  bool
		i  int
		i8 int8
		f  float64
		c  complex128
		p  *int
		s  string
		sl []int
		m  map[string]int
		ch chan int
		fn func()
		a  any
		e  error
		ar [3]int32
		z  struct{}
	)
	row := func(name string, size, align uintptr) { fmt.Printf("%-11s size %2d  align %d\n", name, size, align) }
	row("bool", unsafe.Sizeof(b), unsafe.Alignof(b))
	row("int8", unsafe.Sizeof(i8), unsafe.Alignof(i8))
	row("int", unsafe.Sizeof(i), unsafe.Alignof(i))
	row("float64", unsafe.Sizeof(f), unsafe.Alignof(f))
	row("complex128", unsafe.Sizeof(c), unsafe.Alignof(c))
	row("*int", unsafe.Sizeof(p), unsafe.Alignof(p))
	row("string", unsafe.Sizeof(s), unsafe.Alignof(s))
	row("[]int", unsafe.Sizeof(sl), unsafe.Alignof(sl))
	row("map", unsafe.Sizeof(m), unsafe.Alignof(m))
	row("chan", unsafe.Sizeof(ch), unsafe.Alignof(ch))
	row("func()", unsafe.Sizeof(fn), unsafe.Alignof(fn))
	row("any", unsafe.Sizeof(a), unsafe.Alignof(a))
	row("error", unsafe.Sizeof(e), unsafe.Alignof(e))
	row("[3]int32", unsafe.Sizeof(ar), unsafe.Alignof(ar))
	row("struct{}", unsafe.Sizeof(z), unsafe.Alignof(z))
}
