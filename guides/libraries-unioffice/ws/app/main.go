package main

import (
	"fmt"
	"log"
	"os"

	"github.com/unidoc/unioffice/v2/common/license"
	"github.com/unidoc/unioffice/v2/document"
)

func main() {
	// Your own name for the variable; UniOffice does not read it for you.
	if key := os.Getenv("UNIOFFICE_API_KEY"); key != "" {
		if err := license.SetMeteredKey(key); err != nil {
			log.Fatal(err)
		}
	}

	doc := document.New()

	title := doc.AddParagraph().AddRun()
	title.AddText("Invoice 1042")
	title.Properties().SetBold(true)

	doc.AddParagraph().AddRun().AddText("Thanks for your order of 3 desk lamps.")

	table := doc.AddTable()
	for _, line := range [][]string{{"Desk lamp", "2", "49.00"}, {"HDMI cable", "3", "21.75"}} {
		row := table.AddRow()
		for _, cell := range line {
			row.AddCell().AddParagraph().AddRun().AddText(cell)
		}
	}

	if err := doc.SaveToFile("invoice.docx"); err != nil {
		log.Fatal(err)
	}
	fmt.Println("saved invoice.docx")
}
