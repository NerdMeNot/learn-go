package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/apache/arrow-go/v18/arrow"
	"github.com/apache/arrow-go/v18/arrow/array"
	"github.com/apache/arrow-go/v18/arrow/memory"
	"github.com/apache/arrow-go/v18/parquet"
	"github.com/apache/arrow-go/v18/parquet/compress"
	"github.com/apache/arrow-go/v18/parquet/file"
	"github.com/apache/arrow-go/v18/parquet/pqarrow"
)

// counting wraps a file and adds up the bytes asked of the disk.
type counting struct {
	*os.File
	bytes int64
}

func (c *counting) ReadAt(p []byte, off int64) (int, error) {
	n, err := c.File.ReadAt(p, off)
	c.bytes += int64(n)
	return n, err
}

func main() {
	const rows = 200_000
	mem := memory.DefaultAllocator

	// Five columns of numbers: id, a, b, c, d.
	names := []string{"id", "a", "b", "c", "d"}
	fields := make([]arrow.Field, len(names))
	for i, n := range names {
		fields[i] = arrow.Field{Name: n, Type: arrow.PrimitiveTypes.Int64}
	}
	schema := arrow.NewSchema(fields, nil)
	bld := array.NewRecordBuilder(mem, schema)
	defer bld.Release()
	for i := 0; i < rows; i++ {
		for c := range names {
			// Mixed-up but repeatable numbers, so no column is trivially compressible.
			bld.Field(c).(*array.Int64Builder).Append(int64(i)*int64(c+7919) ^ int64(i>>3)*104729)
		}
	}
	rec := bld.NewRecordBatch()
	defer rec.Release()
	tbl := array.NewTableFromRecords(schema, []arrow.RecordBatch{rec})
	defer tbl.Release()

	f, err := os.CreateTemp("", "columns-*.parquet")
	if err != nil {
		log.Fatal(err)
	}
	defer os.Remove(f.Name())
	props := parquet.NewWriterProperties(parquet.WithCompression(compress.Codecs.Zstd))
	if err := pqarrow.WriteTable(tbl, f, 50_000, props, pqarrow.DefaultWriterProps()); err != nil {
		log.Fatal(err)
	}
	f.Close()
	info, _ := os.Stat(f.Name())
	fmt.Println("file size:", info.Size(), "bytes,", rows, "rows, 5 columns")

	readCols := func(cols []int) {
		raw, err := os.Open(f.Name())
		if err != nil {
			log.Fatal(err)
		}
		defer raw.Close()
		c := &counting{File: raw}
		pf, err := file.NewParquetReader(c)
		if err != nil {
			log.Fatal(err)
		}
		defer pf.Close()
		fr, err := pqarrow.NewFileReader(pf, pqarrow.ArrowReadProperties{}, mem)
		if err != nil {
			log.Fatal(err)
		}
		var groups []int
		for g := 0; g < pf.NumRowGroups(); g++ {
			groups = append(groups, g)
		}
		got, err := fr.ReadRowGroups(context.Background(), cols, groups)
		if err != nil {
			log.Fatal(err)
		}
		defer got.Release()
		fmt.Printf("read %d column(s), %d rows: %d bytes asked of the disk\n", got.NumCols(), got.NumRows(), c.bytes)
	}
	readCols([]int{2})
	readCols([]int{0, 1, 2, 3, 4})
}
