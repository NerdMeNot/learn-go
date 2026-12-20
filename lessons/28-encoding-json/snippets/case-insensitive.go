package main

import (
	"encoding/json"
	"fmt"
)

type Transfer struct {
	To     string `json:"to"`
	Amount int    `json:"amount"`
}

func main() {
	var t Transfer
	err := json.Unmarshal([]byte(`{"TO": "bo", "AMOUNT": 5}`), &t)
	fmt.Printf("upper case keys: %+v err: %v\n", t, err)

	// Two keys that differ only in case, and a duplicate: the last one wins.
	t = Transfer{}
	err = json.Unmarshal([]byte(`{"to": "bo", "amount": 5, "Amount": 5000}`), &t)
	fmt.Printf("last one wins:   %+v err: %v\n", t, err)
}
