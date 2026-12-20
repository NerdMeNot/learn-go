package main

import (
	"fmt"
	"log"

	"github.com/gocarina/gocsv"
)

type Line struct {
	Item     string  `csv:"item"`
	Quantity int     `csv:"quantity"`
	Price    float64 `csv:"price"`
}

type Pointer struct {
	Item     string `csv:"item"`
	Quantity *int   `csv:"quantity"`
}

type PointerOmit struct {
	Item     string `csv:"item"`
	Quantity *int   `csv:"quantity,omitempty"`
}

const input = `item,quantity,price
pencil,12,0.5
stapler,,"1,234"
glue,2.9,"1,5"
`

func show(item string, q *int) {
	if q == nil {
		fmt.Printf("  %s: nil\n", item)
		return
	}
	fmt.Printf("  %s: %d\n", item, *q)
}

func main() {
	var lines []Line
	if err := gocsv.UnmarshalString(input, &lines); err != nil {
		log.Fatal(err)
	}
	for _, l := range lines {
		fmt.Printf("%+v\n", l)
	}

	var plain []Pointer
	if err := gocsv.UnmarshalString(input, &plain); err != nil {
		log.Fatal(err)
	}
	fmt.Println("\n*int:")
	for _, p := range plain {
		show(p.Item, p.Quantity)
	}

	var omit []PointerOmit
	if err := gocsv.UnmarshalString(input, &omit); err != nil {
		log.Fatal(err)
	}
	fmt.Println("\n*int with omitempty:")
	for _, p := range omit {
		show(p.Item, p.Quantity)
	}
}
