package main

import (
	"fmt"
	"strconv"
)

func main() {
	n := 65
	fmt.Println("item " + strconv.Itoa(n))  // the digits
	fmt.Println("item " + fmt.Sprint(n))    // also the digits
	fmt.Println("rune: " + string(rune(n))) // the character with code 65, when you mean it
}
