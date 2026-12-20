package main

import (
	"fmt"
	"log"

	"github.com/gomutex/godocx"
)

func main() {
	doc, err := godocx.NewDocument()
	if err != nil {
		log.Fatal(err)
	}
	doc.AddParagraph("Invoice 1042").AddText("!").Bold(true)
	doc.AddParagraph("Thanks for your order of 3 desk lamps.")

	table := doc.AddTable()
	for _, line := range [][]string{{"Desk lamp", "2", "49.00"}, {"HDMI cable", "3", "21.75"}} {
		row := table.AddRow()
		for _, cell := range line {
			row.AddCell().AddParagraph(cell)
		}
	}

	if err := doc.SaveTo("invoice.docx"); err != nil {
		log.Fatal(err)
	}

	back, err := godocx.OpenDocument("invoice.docx")
	if err != nil {
		log.Fatal(err)
	}
	for _, child := range back.Document.Body.Children {
		if child.Para == nil {
			continue
		}
		for _, c := range child.Para.GetCT().Children {
			if c.Run == nil {
				continue
			}
			for _, rc := range c.Run.Children {
				if rc.Text != nil {
					fmt.Printf("%q\n", rc.Text.Text)
				}
			}
		}
	}
}
