package main

import (
	"fmt"
	"image/color"
	"os"

	"github.com/kovidgoyal/imaging"
)

func main() {
	img := imaging.New(64, 64, color.Transparent)

	err := imaging.Save(img, "out.webp")
	fmt.Println("Save to out.webp:", err)

	st, statErr := os.Stat("out.webp")
	if statErr != nil {
		fmt.Println("out.webp:", statErr)
		return
	}
	fmt.Println("out.webp is on disk,", st.Size(), "bytes")
}
