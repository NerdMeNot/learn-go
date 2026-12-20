// Write a small invoice to an .xlsx file, then open the file and read it back.
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/xuri/excelize/v2"
)

const sheet = "Sheet1"

func write(path string) error {
	f := excelize.NewFile()
	defer f.Close()

	rows := [][]any{
		{"Item", "Ordered", "Price"},
		{"Desk lamp", time.Date(2026, 3, 4, 0, 0, 0, 0, time.UTC), 39.50},
		{"Notebook", time.Date(2026, 3, 11, 0, 0, 0, 0, time.UTC), 6.25},
	}
	for i, row := range rows {
		if err := f.SetSheetRow(sheet, fmt.Sprintf("A%d", i+1), &row); err != nil {
			return err
		}
	}
	if err := f.SetCellValue(sheet, "A4", "Total"); err != nil {
		return err
	}
	if err := f.SetCellFormula(sheet, "C4", "SUM(C2:C3)"); err != nil {
		return err
	}
	return f.SaveAs(path)
}

func read(path string) error {
	f, err := excelize.OpenFile(path)
	if err != nil {
		return err
	}
	defer f.Close()

	rows, err := f.GetRows(sheet)
	if err != nil {
		return err
	}
	for i, row := range rows {
		fmt.Printf("row %d  %q\n", i+1, row)
	}

	raw, err := f.GetCellValue(sheet, "B2", excelize.Options{RawCellValue: true})
	if err != nil {
		return err
	}
	fmt.Printf("\nB2, raw:        %q\n", raw)

	total, err := f.CalcCellValue(sheet, "C4")
	if err != nil {
		return err
	}
	fmt.Printf("C4, calculated: %q\n", total)
	return nil
}

func main() {
	if err := write("invoice.xlsx"); err != nil {
		log.Fatal(err)
	}
	if err := read("invoice.xlsx"); err != nil {
		log.Fatal(err)
	}
}
