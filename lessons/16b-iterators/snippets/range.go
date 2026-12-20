package main

import "fmt"

func playlist(yield func(string) bool) {
	for _, song := range []string{"Sunrise", "Slow Train", "Home"} {
		if !yield(song) {
			return
		}
	}
}

func main() {
	for song := range playlist {
		fmt.Println("playing:", song)
		if song == "Slow Train" {
			break
		}
	}
	fmt.Println("music off")
}
