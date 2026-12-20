package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/jszwec/csvutil"
)

type Customer struct {
	Name  string `csv:"name"`
	Seats int    `csv:"seats"`
}

const sheet = `name,seats
Ada,3
Grace,
Lin,2
Zed,four
Kay,1
`

func main() {
	var customers []Customer
	err := csvutil.Unmarshal([]byte(sheet), &customers)
	fmt.Println("Unmarshal error:", err)
	fmt.Println("Unmarshal result:", customers)

	dec, err := csvutil.NewDecoder(csv.NewReader(strings.NewReader(sheet)))
	if err != nil {
		fmt.Println(err)
		return
	}
	var good []Customer
	for {
		var c Customer
		err := dec.Decode(&c)
		if err == io.EOF {
			break
		}
		var de *csvutil.DecodeError
		if errors.As(err, &de) {
			fmt.Printf("skipping line %d, column %s: %v\n", de.Line, de.Field, de.Err)
			continue
		}
		if err != nil {
			fmt.Println(err)
			return
		}
		good = append(good, c)
	}
	fmt.Println("Decoder kept:", good)
}
