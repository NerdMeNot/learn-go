package main

import "fmt"

func main() {
	playlist := []string{"intro", "verse", "chorus", "outro"}
	shorter := append(playlist[:1], playlist[2:]...) // remove index 1
	fmt.Println("shorter: ", shorter)
	fmt.Println("playlist:", playlist) // same array, so it sees the shift
}
