package main

import "fmt"

func main() {
	eggs := 6
	defer fmt.Println("plain defer sees:", eggs)
	defer func() { fmt.Println("func literal sees:", eggs) }()

	eggs = 2 // we used four in the cake
	fmt.Println("done baking")
}
