package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/apache/arrow-go/v18/arrow"
	"github.com/apache/arrow-go/v18/arrow/array"
	"github.com/apache/arrow-go/v18/arrow/csv"
	"github.com/apache/arrow-go/v18/arrow/memory"
	"github.com/apache/arrow-go/v18/parquet"
	"github.com/apache/arrow-go/v18/parquet/compress"
	"github.com/apache/arrow-go/v18/parquet/pqarrow"
)

func main() {
	const rows = 200_000
	schema := arrow.NewSchema([]arrow.Field{
		{Name: "id", Type: arrow.PrimitiveTypes.Int64},
		{Name: "customer", Type: arrow.BinaryTypes.String},
		{Name: "status", Type: arrow.BinaryTypes.String},
		{Name: "amount", Type: arrow.PrimitiveTypes.Float64},
		{Name: "placed", Type: arrow.FixedWidthTypes.Date32},
	}, nil)

	customers := []string{"Ada", "Grace", "Linus", "Barbara", "Ken", "Margaret", "Dennis"}
	statuses := []string{"paid", "paid", "paid", "shipped", "refunded"}

	bld := array.NewRecordBuilder(memory.DefaultAllocator, schema)
	defer bld.Release()
	for i := 0; i < rows; i++ {
		bld.Field(0).(*array.Int64Builder).Append(int64(1000 + i))
		bld.Field(1).(*array.StringBuilder).Append(customers[i*31%len(customers)])
		bld.Field(2).(*array.StringBuilder).Append(statuses[i*17%len(statuses)])
		bld.Field(3).(*array.Float64Builder).Append(float64(500+i*37%9500) / 100)
		bld.Field(4).(*array.Date32Builder).Append(arrow.Date32(20500 + i/700))
	}
	rec := bld.NewRecordBatch()
	defer rec.Release()
	tbl := array.NewTableFromRecords(schema, []arrow.RecordBatch{rec})
	defer tbl.Release()

	var asCSV bytes.Buffer
	w := csv.NewWriter(&asCSV, schema, csv.WithHeader(true))
	if err := w.Write(rec); err != nil {
		log.Fatal(err)
	}
	if err := w.Flush(); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%-24s %9d bytes\n", "CSV", asCSV.Len())

	for _, c := range []struct {
		name  string
		props *parquet.WriterProperties
	}{
		{"Parquet, default", parquet.NewWriterProperties()},
		{"Parquet, no dictionary", parquet.NewWriterProperties(parquet.WithDictionaryDefault(false))},
		{"Parquet, Snappy", parquet.NewWriterProperties(parquet.WithCompression(compress.Codecs.Snappy))},
		{"Parquet, Zstd", parquet.NewWriterProperties(parquet.WithCompression(compress.Codecs.Zstd))},
	} {
		var buf bytes.Buffer
		if err := pqarrow.WriteTable(tbl, &buf, 64*1024, c.props, pqarrow.DefaultWriterProps()); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%-24s %9d bytes\n", c.name, buf.Len())
	}
}
