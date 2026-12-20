package main

import "fmt"

func main() {
	n := 5
	switch {
	case n > 3:
		fmt.Println("n > 3")
		fallthrough
	case n > 100:
		fmt.Println("n > 100")
	case n > 0:
		fmt.Println("n > 0")
	}
}
