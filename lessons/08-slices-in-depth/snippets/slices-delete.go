package main

import (
	"fmt"
	"slices"
)

func main() {
	playlist := []string{"intro", "verse", "chorus", "outro"}
	shorter := slices.Delete(playlist, 1, 2) // remove index 1
	fmt.Printf("shorter:  %q\n", shorter)
	fmt.Printf("playlist: %q\n", playlist) // still length 4
}
