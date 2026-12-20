package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"

	"github.com/parquet-go/parquet-go"
)

type Row struct {
	ID int64 `parquet:"id"`
}

func main() {
	var buf bytes.Buffer
	if err := parquet.Write(&buf, []Row{{1}, {2}, {3}, {4}, {5}}); err != nil {
		log.Fatal(err)
	}
	read := func(loop string) {
		r := parquet.NewGenericReader[Row](bytes.NewReader(buf.Bytes()))
		defer r.Close()
		batch := make([]Row, 3)
		var seen []int64
		for {
			n, err := r.Read(batch)
			fmt.Printf("  Read returned n=%d err=%v\n", n, err)
			if loop == "natural" && err != nil {
				break
			}
			for _, row := range batch[:n] {
				seen = append(seen, row.ID)
			}
			if err != nil {
				if !errors.Is(err, io.EOF) {
					log.Fatal(err)
				}
				break
			}
		}
		fmt.Println("  rows seen:", seen)
	}
	fmt.Println("the loop you'd write first:")
	read("natural")
	fmt.Println("process the rows, then look at the error:")
	read("careful")
}
