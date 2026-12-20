package main

import "fmt"

type Perm uint8

const (
	Read  Perm = 1 << iota // 1
	Write                  // 2
	Exec                   // 4
)

func main() {
	p := Read | Write
	fmt.Printf("p: %03b\n", p)
	fmt.Println("can write:", p&Write != 0)
	fmt.Println("can exec:", p&Exec != 0)
	p &^= Write // clear the Write bit
	fmt.Printf("after &^= Write: %03b\n", p)
}
