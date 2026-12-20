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
	playlist(func(song string) bool {
		fmt.Println("playing:", song)
		return song != "Slow Train" // false means "that's enough"
	})
}
