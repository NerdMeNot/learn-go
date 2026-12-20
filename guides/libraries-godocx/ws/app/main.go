package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/gomutex/godocx"
	"github.com/gomutex/godocx/docx"
)

func main() {
	doc, err := godocx.NewDocument()
	if err != nil {
		log.Fatal(err)
	}

	if _, err := doc.AddHeading("Invoice 1042", 1); err != nil {
		log.Fatal(err)
	}

	p := doc.AddParagraph("Thanks for your order. Payment is due ")
	p.AddText("within 14 days").Bold(true)
	p.AddText(".")

	table := doc.AddTable()
	table.Style("TableGrid")
	for _, line := range [][2]string{{"Desk lamp", "24.00"}, {"Bulb", "3.50"}} {
		row := table.AddRow()
		row.AddCell().AddParagraph(line[0])
		row.AddCell().AddParagraph(line[1])
	}

	dir, err := os.MkdirTemp("", "godocx")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "invoice.docx")

	if err := doc.SaveTo(path); err != nil {
		log.Fatal(err)
	}

	// Open it again and look at what is in there.
	again, err := godocx.OpenDocument(path)
	if err != nil {
		log.Fatal(err)
	}
	describe(again)
}

func describe(doc *docx.RootDoc) {
	for _, child := range doc.Document.Body.Children {
		switch {
		case child.Para != nil:
			ct := child.Para.GetCT()

			style := "Normal"
			if ct.Property != nil && ct.Property.Style != nil {
				style = ct.Property.Style.Val
			}

			var runs []string
			for _, c := range ct.Children {
				if c.Run == nil {
					continue
				}
				var text strings.Builder
				for _, rc := range c.Run.Children {
					if rc.Text != nil {
						text.WriteString(rc.Text.Text)
					}
				}
				runs = append(runs, text.String())
			}
			fmt.Printf("%-8s %q\n", style, runs)
		case child.Table != nil:
			fmt.Println("table    (no exported way to read its cells)")
		}
	}
}
