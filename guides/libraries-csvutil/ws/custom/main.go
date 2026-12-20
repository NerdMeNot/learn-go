package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"strings"
	"time"

	"github.com/jszwec/csvutil"
)

type Booking struct {
	Guest string            `csv:"guest"`
	Night time.Time         `csv:"night"`
	Extra map[string]string `csv:"-"`
}

const file = `guest;night;room;floor
Ada;04/03/2026;12;1
Grace;01/04/2026;31;3
`

func main() {
	r := csv.NewReader(strings.NewReader(file))
	r.Comma = ';'

	dec, err := csvutil.NewDecoder(r)
	if err != nil {
		log.Fatal(err)
	}
	dec.Register(func(data []byte, t *time.Time) error {
		parsed, err := time.Parse("02/01/2006", string(data))
		if err != nil {
			return err
		}
		*t = parsed
		return nil
	})

	header := dec.Header()
	for {
		b := Booking{Extra: map[string]string{}}
		err := dec.Decode(&b)
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatal(err)
		}
		for _, i := range dec.Unused() {
			b.Extra[header[i]] = dec.Record()[i]
		}
		fmt.Printf("%s stays on %s, extra columns: %v\n", b.Guest, b.Night.Format("2 January 2006"), b.Extra)
	}
}
