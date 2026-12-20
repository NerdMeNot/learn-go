// Code written the way Go 1.17 needed it. go fix brings it up to date.
package main

import (
	"fmt"
	"strings"
)

func biggest(xs []int) int {
	m := xs[0]
	for i := 0; i < len(xs); i++ {
		if xs[i] > m {
			m = xs[i]
		}
	}
	return m
}

func show(v interface{}) string {
	return fmt.Sprintf("<%v>", v)
}

func main() {
	for i := 0; i < 3; i++ {
		fmt.Print(i, " ")
	}
	for _, part := range strings.Split("a,b,c", ",") {
		fmt.Print(part, " ")
	}
	fmt.Println(biggest([]int{3, 9, 2}), show(1))
}
