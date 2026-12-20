package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/parquet-go/parquet-go"
)

type Row struct {
	ID   int64  `parquet:"id"`
	Name string `parquet:"name"`
}

func write(closeIt bool) []byte {
	var buf bytes.Buffer
	w := parquet.NewGenericWriter[Row](&buf)
	if _, err := w.Write([]Row{{1, "Ada"}, {2, "Grace"}}); err != nil {
		log.Fatal(err)
	}
	if closeIt {
		if err := w.Close(); err != nil {
			log.Fatal(err)
		}
	}
	return buf.Bytes()
}

func main() {
	for _, closeIt := range []bool{false, true} {
		data := write(closeIt)
		fmt.Printf("closed=%v: %d bytes written\n", closeIt, len(data))
		f, err := parquet.OpenFile(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			fmt.Println("  OpenFile error:", err)
			continue
		}
		fmt.Println("  OpenFile ok, rows:", f.NumRows())
	}
}
