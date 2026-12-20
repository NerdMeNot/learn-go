package main

import "fmt"

func main() {
	path := []string{"home", "ana"}
	path = append(path, "docs")

	photos := append(path, "photos")
	music := append(path, "music")

	fmt.Println("photos:", photos)
	fmt.Println("music:", music)
}
