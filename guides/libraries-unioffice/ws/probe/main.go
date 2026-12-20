package main

import (
	"bytes"
	"fmt"

	"github.com/unidoc/unioffice/v2/document"
	"github.com/unidoc/unioffice/v2/presentation"
	"github.com/unidoc/unioffice/v2/spreadsheet"
)

func main() {
	fmt.Println("start")
	doc := document.New()
	fmt.Println("document.New ok")
	doc.AddParagraph().AddRun().AddText("hello")
	fmt.Println("add text ok")
	var buf bytes.Buffer
	err := doc.Save(&buf)
	fmt.Println("save docx:", err, buf.Len())

	wb := spreadsheet.New()
	sheet := wb.AddSheet()
	sheet.Cell("A1").SetString("hello")
	buf.Reset()
	err = wb.Save(&buf)
	fmt.Println("save xlsx:", err, buf.Len())

	ppt := presentation.New()
	buf.Reset()
	err = ppt.Save(&buf)
	fmt.Println("save pptx:", err, buf.Len())
}
