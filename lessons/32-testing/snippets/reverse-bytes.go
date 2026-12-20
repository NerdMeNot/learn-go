package main

import "fmt"

// Reverse swaps the bytes of s end to end.
func Reverse(s string) string {
	b := []byte(s)
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
	return string(b)
}

func main() {
	fmt.Printf("%q\n", Reverse("hello"))
	fmt.Printf("%q\n", Reverse("né"))
}
