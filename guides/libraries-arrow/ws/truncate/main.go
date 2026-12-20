package main

import (
	"fmt"
	"strings"

	"github.com/apache/arrow-go/v18/arrow"
	"github.com/apache/arrow-go/v18/arrow/csv"
)

const orders = `id,customer,amount
1001,Ada,19.50
1002,Grace,
1003,Linus,26.25
1004,Barbara,8.00
1005,Ken,12.75
`

var schema = arrow.NewSchema([]arrow.Field{
	{Name: "id", Type: arrow.PrimitiveTypes.Int64},
	{Name: "customer", Type: arrow.BinaryTypes.String},
	{Name: "amount", Type: arrow.PrimitiveTypes.Float64, Nullable: true},
}, nil)

func load(opts ...csv.Option) {
	opts = append([]csv.Option{csv.WithHeader(true)}, opts...)
	rdr := csv.NewReader(strings.NewReader(orders), schema, opts...)
	defer rdr.Release()

	n := 0
	for rdr.Next() {
		rec := rdr.RecordBatch()
		n += int(rec.NumRows())
		fmt.Println("  ", rec.Column(0), rec.Column(1), rec.Column(2))
	}
	fmt.Println("  rows loaded:", n)
	fmt.Println("  rdr.Err():  ", rdr.Err())
}

func main() {
	fmt.Println("default options, five rows in the file:")
	load()

	fmt.Println("\nwith WithNullReader(true):")
	load(csv.WithNullReader(true))
}
