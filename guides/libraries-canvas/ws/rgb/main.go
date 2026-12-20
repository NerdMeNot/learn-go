package main

import (
	"fmt"

	"github.com/tdewolff/canvas"
)

func main() {
	// An older tutorial, or an assistant that learned from one, writes red like this.
	red := canvas.RGB(255, 0, 0)
	fmt.Printf("RGB(255, 0, 0) gives R=%d G=%d B=%d A=%d\n", red.R, red.G, red.B, red.A)

	// In this version the channels run from 0 to 1.
	fmt.Printf("RGB(1, 0, 0)   gives R=%d\n", canvas.RGB(1, 0, 0).R)
	fmt.Printf("Hex(\"#f00\")    gives R=%d\n", canvas.Hex("#f00").R)

	// Half transparent red.
	half := canvas.RGBA(1, 0, 0, 0.5)
	fmt.Printf("RGBA(1, 0, 0, 0.5) gives R=%d A=%d\n", half.R, half.A)
}
