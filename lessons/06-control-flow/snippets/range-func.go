package main

import (
	"fmt"
	"slices"
)

func main() {
	names := []string{"ana", "bo", "cy"}
	for i, name := range slices.Backward(names) {
		fmt.Println(i, name)
	}
}
