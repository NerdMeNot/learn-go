package main

import (
	"fmt"
	"strings"
	"unsafe"
)

func main() {
	short := "Leeds"
	long := strings.Repeat("Leeds ", 1000)

	fmt.Println(len(short), "bytes of text, the string is", unsafe.Sizeof(short), "bytes")
	fmt.Println(len(long), "bytes of text, the string is", unsafe.Sizeof(long), "bytes")
}
