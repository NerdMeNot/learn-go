package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

func main() {
	songs := []string{"Sunrise", "Slow Train", "Home"}
	for i, song := range slices.Backward(songs) {
		fmt.Println(i, song)
	}

	plays := map[string]int{"Sunrise": 5, "Home": 3}
	fmt.Println(slices.Sorted(maps.Keys(plays)))

	for genre := range strings.SplitSeq("folk,jazz,rock", ",") {
		fmt.Println(genre)
	}
}
