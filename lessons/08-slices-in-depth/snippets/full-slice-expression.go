package main

import "fmt"

func main() {
	playlist := []string{"intro", "verse", "chorus", "outro"}
	opening := playlist[:2:2] // len 2, cap 2: no spare room
	fmt.Println("opening: ", opening, "len:", len(opening), "cap:", cap(opening))

	opening = append(opening, "remix")
	fmt.Println("opening: ", opening)
	fmt.Println("playlist:", playlist)
}
