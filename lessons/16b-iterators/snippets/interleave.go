package main

import "fmt"

func playlist(yield func(string) bool) {
	for _, song := range []string{"Sunrise", "Slow Train", "Home"} {
		fmt.Println("playlist: here's", song)
		more := yield(song)
		fmt.Println("playlist: yield said", more)
		if !more {
			return
		}
	}
}

func main() {
	for song := range playlist {
		fmt.Println("    loop: playing", song)
		if song == "Slow Train" {
			break
		}
	}
	fmt.Println("music off")
}
