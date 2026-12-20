// A request body with junk after the JSON.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type Payment struct {
	Amount int `json:"amount"`
}

const body = `{"amount": 5} {"amount": 5000}`

func main() {
	var a Payment
	fmt.Println("Unmarshal:    ", json.Unmarshal([]byte(body), &a))

	var b Payment
	dec := json.NewDecoder(strings.NewReader(body))
	err := dec.Decode(&b)
	fmt.Println("Decode:       ", err, "amount:", b.Amount)

	// The check: after your one value there must be nothing left.
	var extra any
	err = dec.Decode(&extra)
	fmt.Println("second Decode:", err, "extra:", extra)
	fmt.Println("body was one value:", err == io.EOF)
}
