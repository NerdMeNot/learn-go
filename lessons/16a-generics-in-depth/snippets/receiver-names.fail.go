package main

import (
	"fmt"
	"strconv"
)

type Box[T any] struct{ v T }

// [int] here declares a type parameter NAMED int. It hides the int type.
func (b Box[int]) Text() string {
	return strconv.Itoa(b.v)
}

func main() {
	fmt.Println(Box[int]{21}.Text())
}
