package main

import "fmt"

// playlist calls play once for each song.
func playlist(play func(string)) {
	play("Sunrise")
	play("Slow Train")
	play("Home")
}

func main() {
	playlist(func(song string) {
		fmt.Println("playing:", song)
	})
}
