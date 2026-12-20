package main

import (
	"fmt"
	"net"
)

// net picks a DNS resolver at build time: with cgo it can call the C library's.
func main() {
	fmt.Println(net.ParseIP("2001:db8::1"))
}
