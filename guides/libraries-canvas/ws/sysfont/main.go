package main

import (
	"fmt"

	"github.com/tdewolff/canvas"
)

func main() {
	for _, name := range []string{"serif", "DejaVu Sans", "Arial"} {
		_, err := canvas.LoadSystemFont(name, canvas.FontRegular)
		fmt.Printf("LoadSystemFont(%q): %v\n", name, err)
	}
}
