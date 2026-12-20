package main

import "fmt"

func main() {
	// With constants, the compiler does the arithmetic and refuses both lines.
	var big int32 = 2147483647 + 1
	fmt.Println(big, 10/0)
}
