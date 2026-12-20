package main

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"log"
	"math/rand/v2"
	"strconv"

	"github.com/parquet-go/parquet-go"
)

// The same four columns, with different tags.
type Plain struct {
	ID       int64   `parquet:"id"`
	Customer string  `parquet:"customer"`
	Country  string  `parquet:"country"`
	Amount   float64 `parquet:"amount"`
}

type Zstd struct {
	ID       int64   `parquet:"id,zstd"`
	Customer string  `parquet:"customer,zstd"`
	Country  string  `parquet:"country,zstd"`
	Amount   float64 `parquet:"amount,zstd"`
}

type Dict struct {
	ID       int64   `parquet:"id"`
	Customer string  `parquet:"customer,dict"`
	Country  string  `parquet:"country,dict"`
	Amount   float64 `parquet:"amount"`
}

type Both struct {
	ID       int64   `parquet:"id,delta,zstd"`
	Customer string  `parquet:"customer,dict,zstd"`
	Country  string  `parquet:"country,dict,zstd"`
	Amount   float64 `parquet:"amount,zstd"`
}

const rows = 200_000

func size[T any](data []T) int {
	var buf bytes.Buffer
	if err := parquet.Write(&buf, data); err != nil {
		log.Fatal(err)
	}
	return buf.Len()
}

func convert[T any](plain []Plain, to func(Plain) T) []T {
	out := make([]T, len(plain))
	for i, p := range plain {
		out[i] = to(p)
	}
	return out
}

func main() {
	rng := rand.New(rand.NewPCG(1, 2))
	countries := []string{"UK", "US", "FI", "DE", "FR", "IN", "BR", "JP"}
	plain := make([]Plain, rows)
	var csvBuf bytes.Buffer
	w := csv.NewWriter(&csvBuf)
	w.Write([]string{"id", "customer", "country", "amount"})
	for i := range plain {
		p := Plain{
			ID:       int64(i + 1),
			Customer: fmt.Sprintf("customer-%04d", rng.IntN(500)),
			Country:  countries[rng.IntN(len(countries))],
			Amount:   float64(rng.IntN(10_000)) / 100,
		}
		plain[i] = p
		w.Write([]string{strconv.FormatInt(p.ID, 10), p.Customer, p.Country, strconv.FormatFloat(p.Amount, 'f', 2, 64)})
	}
	w.Flush()

	fmt.Printf("%d orders\n", rows)
	fmt.Printf("CSV                      %9d bytes\n", csvBuf.Len())
	fmt.Printf("Parquet, no tags         %9d bytes\n", size(plain))
	fmt.Printf("Parquet, zstd            %9d bytes\n", size(convert(plain, func(p Plain) Zstd { return Zstd(p) })))
	fmt.Printf("Parquet, dict            %9d bytes\n", size(convert(plain, func(p Plain) Dict { return Dict(p) })))
	fmt.Printf("Parquet, delta+dict+zstd %9d bytes\n", size(convert(plain, func(p Plain) Both { return Both(p) })))
}
