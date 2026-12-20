package main

import (
	"fmt"
	"math"
)

func main() {
	total := 7.99

	fmt.Println("int:    ", int(total))
	fmt.Println("rounded:", int(math.Round(total)))
}
