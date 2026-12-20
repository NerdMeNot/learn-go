package main

import (
	"fmt"
	"slices"
)

func main() {
	path := []string{"home", "ana"}
	path = append(path, "docs")
	path = slices.Clip(path) // capacity = length: the next append must copy

	photos := append(path, "photos")
	music := append(path, "music")

	fmt.Println("photos:", photos)
	fmt.Println("music:", music)
}
