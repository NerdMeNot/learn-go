package main

import (
	"fmt"

	"github.com/otiai10/gosseract/v2"

	"example.com/gosseractdemo/internal/scan"
)

func main() {
	for _, scale := range []int{1, 2, 3, 4, 6} {
		img := scan.Lines(scale, "Total due            225.50")
		client := gosseract.NewClient()
		client.SetImageFromBytes(scan.PNG(img))
		text, err := client.Text()
		fmt.Printf("%dx%d: %q %v\n", img.Bounds().Dx(), img.Bounds().Dy(), text, err)
		client.Close()
	}
}
