package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/parquet-go/parquet-go"
)

// The file was written with lowercase column names.
type Written struct {
	ID       int64  `parquet:"id"`
	Customer string `parquet:"customer"`
}

// The reader forgot the tags, so its columns are called ID and Customer.
type Read struct {
	ID       int64
	Customer string
}

// missing lists the columns T expects that the file does not have.
func missing[T any](f *parquet.File) []string {
	var names []string
	for _, field := range parquet.SchemaOf(new(T)).Fields() {
		if _, ok := f.Schema().Lookup(field.Name()); !ok {
			names = append(names, field.Name())
		}
	}
	return names
}

func main() {
	var buf bytes.Buffer
	if err := parquet.Write(&buf, []Written{{1, "Ada"}, {2, "Grace"}}); err != nil {
		log.Fatal(err)
	}
	data := bytes.NewReader(buf.Bytes())

	rows, err := parquet.Read[Read](data, data.Size())
	fmt.Printf("rows=%+v err=%v\n", rows, err)

	f, err := parquet.OpenFile(data, data.Size())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("columns the file doesn't have:", missing[Read](f))
	fmt.Println("with the right tags:", missing[Written](f))
}
