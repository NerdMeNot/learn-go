package main

import (
	"bytes"
	"fmt"
	"log"
	"time"

	"github.com/parquet-go/parquet-go"
)

type Default struct {
	Shipped time.Time `parquet:"shipped"`
}

type Micros struct {
	Shipped time.Time `parquet:"shipped,timestamp(microsecond)"`
}

type Pointer struct {
	Shipped *time.Time `parquet:"shipped"`
}

func roundTrip[T any](row T) T {
	var buf bytes.Buffer
	if err := parquet.Write(&buf, []T{row}); err != nil {
		log.Fatal(err)
	}
	out, err := parquet.Read[T](bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		log.Fatal(err)
	}
	return out[0]
}

func main() {
	var never time.Time // an order that hasn't shipped yet
	fmt.Println("wrote:                    ", never)
	d := roundTrip(Default{never})
	fmt.Println("read back, default:       ", d.Shipped, d.Shipped.IsZero())
	m := roundTrip(Micros{never})
	fmt.Println("read back, microsecond:   ", m.Shipped, m.Shipped.IsZero())
	p := roundTrip(Pointer{nil})
	fmt.Println("read back, *time.Time nil:", p.Shipped)
}
