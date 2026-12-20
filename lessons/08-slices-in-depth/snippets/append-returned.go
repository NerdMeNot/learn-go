package main

import "fmt"

// addSong hands back the playlist with the song added.
func addSong(playlist []string, song string) []string {
	return append(playlist, song)
}

func main() {
	playlist := []string{"intro"}
	playlist = addSong(playlist, "verse")
	fmt.Println(playlist)
}
