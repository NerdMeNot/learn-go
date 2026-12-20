package main

import (
	"fmt"
	"slices"
)

func main() {
	playlist := []string{"intro", "verse", "chorus"}
	mine := slices.Clone(playlist) // a new array with the same songs
	mine[0] = "remix"
	fmt.Println("playlist:", playlist)
	fmt.Println("mine:    ", mine)

	var empty []string
	n := copy(empty, playlist)
	fmt.Println("copied:", n, "into empty:", empty)

	dst := make([]string, len(playlist)) // give dst a length first
	n = copy(dst, playlist)
	fmt.Println("copied:", n, "into dst:", dst)
}
