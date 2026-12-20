package main

import "fmt"

func main() {
	name := "Noël"
	fmt.Println("range gives runes:")
	for i, r := range name {
		fmt.Printf("  at byte %d: %q\n", i, r)
	}
	fmt.Println("indexing gives bytes:")
	for i := range len(name) {
		fmt.Printf("  name[%d] = %x\n", i, name[i])
	}
}
