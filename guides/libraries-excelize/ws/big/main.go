// Export the same orders to .xlsx twice: once a cell at a time, once with StreamWriter.
// Usage: big cells|stream <rows>
package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"syscall"
	"time"

	"github.com/xuri/excelize/v2"
)

func order(n int) []any {
	return []any{n, "Ada Lovelace", "ada@example.com", "London", "paid", 49.90, 3, "standard", "web", "GB"}
}

// cells is the obvious way. The whole sheet is built in memory, then saved.
func cells(f *excelize.File, rows int) error {
	for r := 1; r <= rows; r++ {
		for c, value := range order(r) {
			cell, err := excelize.CoordinatesToCellName(c+1, r)
			if err != nil {
				return err
			}
			if err := f.SetCellValue("Sheet1", cell, value); err != nil {
				return err
			}
		}
	}
	return nil
}

// stream writes each row out as it goes and doesn't keep it.
func stream(f *excelize.File, rows int) error {
	sw, err := f.NewStreamWriter("Sheet1")
	if err != nil {
		return err
	}
	for r := 1; r <= rows; r++ {
		cell, err := excelize.CoordinatesToCellName(1, r)
		if err != nil {
			return err
		}
		if err := sw.SetRow(cell, order(r)); err != nil {
			return err
		}
	}
	return sw.Flush()
}

func main() {
	fill := map[string]func(*excelize.File, int) error{"cells": cells, "stream": stream}[os.Args[1]]
	rows, err := strconv.Atoi(os.Args[2])
	if err != nil {
		log.Fatal(err)
	}

	start := time.Now()
	f := excelize.NewFile()
	defer f.Close()
	if err := fill(f, rows); err != nil {
		log.Fatal(err)
	}
	if err := f.SaveAs("orders.xlsx"); err != nil {
		log.Fatal(err)
	}
	took := time.Since(start)

	var usage syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &usage); err != nil {
		log.Fatal(err)
	}
	// Maxrss is in kilobytes on Linux.
	fmt.Printf("%-6s  %d rows  %4.1fs  peak memory %4d MB\n", os.Args[1], rows, took.Seconds(), usage.Maxrss/1024)
}
