package main

import "fmt"

func main() {
	s := "héllo"
	fmt.Println(len(s), s[1])
	fmt.Printf("%q\n", s[:2])
}
