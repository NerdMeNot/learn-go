package main

import (
	"fmt"
	"strings"
)

func main() {
	sales := "apple pear apple kiwi apple"
	counts := map[string]int{}
	for _, fruit := range strings.Fields(sales) {
		counts[fruit]++
	}
	fmt.Println(counts)
}
