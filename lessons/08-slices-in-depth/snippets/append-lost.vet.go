package main

import "fmt"

// addSong is meant to add a song to the caller's playlist.
func addSong(playlist []string, song string) {
	playlist = append(playlist, song)
}

func main() {
	playlist := []string{"intro"}
	addSong(playlist, "verse")
	fmt.Println(playlist)
}
