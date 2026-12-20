package main

import "fmt"

func main() {
	songs := make([]string, 0, 3) // nothing in it, room for 3
	songs = append(songs, "intro")
	fmt.Println(songs, "len:", len(songs), "cap:", cap(songs))

	slots := make([]string, 3) // three empty strings already in it
	slots[0] = "intro"
	fmt.Printf("%q len: %d\n", slots, len(slots))
}
