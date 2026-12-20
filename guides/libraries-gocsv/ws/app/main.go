package main

import (
	"fmt"
	"log"

	"github.com/gocarina/gocsv"
)

type Order struct {
	ID       int     `csv:"id"`
	Customer string  `csv:"customer"`
	Total    float64 `csv:"total"`
	Shipped  bool    `csv:"shipped"`
	Note     string  `csv:"note,omitempty"`
	Secret   string  `csv:"-"`
}

const input = `shipped,coupon,id,total,customer
yes,SPRING,1,19.50,Ada
no,,2,8.25,Grace
`

func main() {
	var orders []Order
	if err := gocsv.UnmarshalString(input, &orders); err != nil {
		log.Fatal(err)
	}
	for _, o := range orders {
		fmt.Printf("%+v\n", o)
	}

	out, err := gocsv.MarshalString(&orders)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print("\n", out)
}
