package main

import (
	"fmt"
	"strings"

	"github.com/apache/arrow-go/v18/arrow"
	"github.com/apache/arrow-go/v18/arrow/csv"
)

const parcels = `id,zip,weight
1,02134,5
2,90210,5.50
3,10001,7.25
`

func load(opts ...csv.Option) {
	opts = append([]csv.Option{csv.WithHeader(true)}, opts...)
	rdr := csv.NewInferringReader(strings.NewReader(parcels), opts...)
	defer rdr.Release()

	for rdr.Next() {
		rec := rdr.RecordBatch()
		if rec.NumRows() == 0 {
			continue
		}
		fmt.Println("  ", rec.Column(0), rec.Column(1), rec.Column(2))
	}
	if sc := rdr.Schema(); sc != nil {
		for _, f := range sc.Fields() {
			fmt.Printf("    %s: %v\n", f.Name, f.Type)
		}
	}
	fmt.Println("   Err():", rdr.Err())
}

func main() {
	fmt.Println("inferred:")
	load()

	fmt.Println("\nwith the types spelled out for zip and weight:")
	load(csv.WithColumnTypes(map[string]arrow.DataType{
		"zip":    arrow.BinaryTypes.String,
		"weight": arrow.PrimitiveTypes.Float64,
	}))
}
