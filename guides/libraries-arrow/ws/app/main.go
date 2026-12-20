package main

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/apache/arrow-go/v18/arrow"
	"github.com/apache/arrow-go/v18/arrow/array"
	"github.com/apache/arrow-go/v18/arrow/csv"
	"github.com/apache/arrow-go/v18/arrow/math"
	"github.com/apache/arrow-go/v18/arrow/memory"
	"github.com/apache/arrow-go/v18/parquet"
	"github.com/apache/arrow-go/v18/parquet/compress"
	"github.com/apache/arrow-go/v18/parquet/pqarrow"
)

const orders = `id,customer,amount,placed
1001,Ada,19.50,2026-03-04
1002,Grace,,2026-03-05
1003,Linus,26.25,2026-03-05
`

func main() {
	schema := arrow.NewSchema([]arrow.Field{
		{Name: "id", Type: arrow.PrimitiveTypes.Int64},
		{Name: "customer", Type: arrow.BinaryTypes.String},
		{Name: "amount", Type: arrow.PrimitiveTypes.Float64, Nullable: true},
		{Name: "placed", Type: arrow.FixedWidthTypes.Date32},
	}, nil)

	// Read the CSV. A chunk of -1 means "the whole file in one record batch".
	rdr := csv.NewReader(strings.NewReader(orders), schema,
		csv.WithHeader(true), csv.WithChunk(-1), csv.WithNullReader(true))
	defer rdr.Release()
	if !rdr.Next() {
		log.Fatal(rdr.Err())
	}
	rec := rdr.RecordBatch()
	if err := rdr.Err(); err != nil {
		log.Fatal(err)
	}

	fmt.Println(rec.NumRows(), "rows")
	for i, col := range rec.Columns() {
		fmt.Printf("%-9s %v\n", rec.ColumnName(i), col)
	}
	amounts := rec.Column(2).(*array.Float64)
	fmt.Println("total:", math.Float64.Sum(amounts), "from", amounts.Len()-amounts.NullN(), "amounts")

	// Write it as Parquet, into memory, then read it back.
	tbl := array.NewTableFromRecords(schema, []arrow.RecordBatch{rec})
	defer tbl.Release()

	var file bytes.Buffer
	props := parquet.NewWriterProperties(parquet.WithCompression(compress.Codecs.Zstd))
	if err := pqarrow.WriteTable(tbl, &file, 1024, props, pqarrow.DefaultWriterProps()); err != nil {
		log.Fatal(err)
	}

	back, err := pqarrow.ReadTable(context.Background(), bytes.NewReader(file.Bytes()),
		parquet.NewReaderProperties(memory.DefaultAllocator), pqarrow.ArrowReadProperties{}, memory.DefaultAllocator)
	if err != nil {
		log.Fatal(err)
	}
	defer back.Release()

	fmt.Println("\nread back from Parquet:", back.NumRows(), "rows,", back.NumCols(), "columns")
	fmt.Println("amount column has", back.Column(2).Data().NullN(), "null")
	for _, f := range back.Schema().Fields() {
		fmt.Printf("  %-9s %-8v nullable=%v\n", f.Name, f.Type, f.Nullable)
	}
}
