package main

import (
	"fmt"

	"github.com/otiai10/gosseract/v2"

	"example.com/gosseractdemo/internal/scan"
)

func main() {
	langs, err := gosseract.GetAvailableLanguages()
	fmt.Println("installed:", langs, err)

	client := gosseract.NewClient()
	defer client.Close()
	client.SetImageFromBytes(scan.PNG(scan.Lines(1, "Rechnung Nr. 17")))
	client.SetLanguage("deu")
	text, err := client.Text()
	fmt.Printf("Text: %q\nerr: %v\n", text, err)
}
