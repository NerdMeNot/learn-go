package main

import "fmt"

func main() {
	playlist := make([]string, 0, 10) // room for 10, but length 0
	fmt.Println("len:", len(playlist), "cap:", cap(playlist))
	playlist[0] = "intro"
}
