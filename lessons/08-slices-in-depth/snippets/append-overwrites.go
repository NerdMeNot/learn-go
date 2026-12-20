package main

import "fmt"

func main() {
	playlist := []string{"intro", "verse", "chorus", "outro"}
	opening := playlist[:2] // the first two songs
	fmt.Println("opening: ", opening, "len:", len(opening), "cap:", cap(opening))

	opening = append(opening, "remix")
	fmt.Println("opening: ", opening)
	fmt.Println("playlist:", playlist)
}
