// The Java habit: length() counts characters, charAt(1) is the second one.
package main

import "fmt"

func main() {
	s := "héllo"
	fmt.Println(len(s))
	fmt.Println(s[1])
	fmt.Printf("%q\n", s[:2])
	fmt.Println(len("😀"))
}
