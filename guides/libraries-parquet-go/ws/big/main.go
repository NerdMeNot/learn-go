// Write the same orders to a Parquet file with the default writer settings and with row groups.
// Usage: big default|groups <rows>
package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"syscall"
	"time"

	"github.com/parquet-go/parquet-go"
)

type Order struct {
	ID       int64   `parquet:"id"`
	Customer string  `parquet:"customer"`
	Email    string  `parquet:"email"`
	City     string  `parquet:"city"`
	Status   string  `parquet:"status"`
	Amount   float64 `parquet:"amount"`
}

func main() {
	rows, err := strconv.Atoi(os.Args[2])
	if err != nil {
		log.Fatal(err)
	}
	var options []parquet.WriterOption
	if os.Args[1] == "groups" {
		options = append(options, parquet.MaxRowsPerRowGroup(100_000))
	}

	start := time.Now()
	f, err := os.Create("orders.parquet")
	if err != nil {
		log.Fatal(err)
	}
	w := parquet.NewGenericWriter[Order](f, options...)
	batch := make([]Order, 0, 10_000)
	for i := 1; i <= rows; i++ {
		batch = append(batch, Order{int64(i), "Ada Lovelace", "ada@example.com", "London", "paid", 49.90})
		if len(batch) == cap(batch) {
			if _, err := w.Write(batch); err != nil {
				log.Fatal(err)
			}
			batch = batch[:0]
		}
	}
	if err := w.Close(); err != nil {
		log.Fatal(err)
	}
	if err := f.Close(); err != nil {
		log.Fatal(err)
	}
	took := time.Since(start)

	info, err := os.Stat("orders.parquet")
	if err != nil {
		log.Fatal(err)
	}
	var usage syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &usage); err != nil {
		log.Fatal(err)
	}
	// Maxrss is in kilobytes on Linux.
	fmt.Printf("%-7s %d rows  %4.1fs  peak memory %4d MB  file %d MB\n", os.Args[1], rows, took.Seconds(), usage.Maxrss/1024, info.Size()/1024/1024)
}
