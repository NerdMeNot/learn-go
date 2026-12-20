package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/parquet-go/parquet-go"
)

type Order struct {
	ID       int64   `parquet:"id"`
	Customer string  `parquet:"customer"`
	Country  string  `parquet:"country"`
	Amount   float64 `parquet:"amount"`
}

type Amount struct {
	Amount float64 `parquet:"amount"`
}

func main() {
	dir, err := os.MkdirTemp("", "orders")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "orders.parquet")

	orders := []Order{
		{1, "Ada", "UK", 19.99},
		{2, "Grace", "US", 5.00},
		{3, "Linus", "FI", 42.50},
	}
	if err := parquet.WriteFile(path, orders); err != nil {
		log.Fatal(err)
	}

	back, err := parquet.ReadFile[Order](path)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("rows read back:", back)

	f, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		log.Fatal(err)
	}
	pf, err := parquet.OpenFile(f, info.Size())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(pf.Schema())
	fmt.Println("rows:", pf.NumRows(), "row groups:", len(pf.RowGroups()))

	amounts, err := parquet.ReadFile[Amount](path)
	if err != nil {
		log.Fatal(err)
	}
	total := 0.0
	for _, a := range amounts {
		total += a.Amount
	}
	fmt.Printf("total from the amount column alone: %.2f\n", total)
}
