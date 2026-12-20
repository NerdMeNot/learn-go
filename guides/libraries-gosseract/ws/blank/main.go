package main

import (
	"fmt"

	"github.com/otiai10/gosseract/v2"

	"example.com/gosseractdemo/internal/scan"
)

func main() {
	client := gosseract.NewClient()
	defer client.Close()
	client.SetImageFromBytes(scan.PNG(scan.Lines(1, "")))
	text, err := client.Text()
	fmt.Printf("%q %v\n", text, err)
	var c2 = gosseract.NewClient()
	defer c2.Close()
	text, err = c2.Text()
	fmt.Printf("%q %v\n", text, err)
}
