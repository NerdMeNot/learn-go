// Three IDs go into a spreadsheet and are read back out of it.
package main

import (
	"fmt"
	"log"

	"github.com/xuri/excelize/v2"
)

func main() {
	f := excelize.NewFile()
	rows := [][]any{
		{"card token, as an int64", int64(4929000012345678)},
		{"order ID, as an int64", int64(1846734959023718401)},
		{"order ID, as a string", "1846734959023718401"},
	}
	for i, row := range rows {
		if err := f.SetSheetRow("Sheet1", fmt.Sprintf("A%d", i+1), &row); err != nil {
			log.Fatal(err)
		}
	}
	if err := f.SaveAs("ids.xlsx"); err != nil {
		log.Fatal(err)
	}

	show("GetRows(sheet)")
	show("GetRows(sheet, excelize.Options{RawCellValue: true})", excelize.Options{RawCellValue: true})
}

// show opens the file fresh and prints what GetRows returns.
func show(label string, opts ...excelize.Options) {
	f, err := excelize.OpenFile("ids.xlsx")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	rows, err := f.GetRows("Sheet1", opts...)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(label)
	for _, row := range rows {
		fmt.Printf("  %-25s %s\n", row[0], row[1])
	}
}
