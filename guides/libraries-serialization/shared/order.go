package main

import "time"

// Order is the value every program on the page encodes. Each format
// reads its own struct tag, so every field carries one per format.
type Order struct {
	ID       int64     `json:"id" yaml:"id" toml:"id" msgpack:"id" cbor:"id"`
	Customer string    `json:"customer" yaml:"customer" toml:"customer" msgpack:"customer" cbor:"customer"`
	Items    []Item    `json:"items" yaml:"items" toml:"items" msgpack:"items" cbor:"items"`
	Placed   time.Time `json:"placed" yaml:"placed" toml:"placed" msgpack:"placed" cbor:"placed"`
	Paid     bool      `json:"paid" yaml:"paid" toml:"paid" msgpack:"paid" cbor:"paid"`
	Note     string    `json:"note,omitempty" yaml:"note,omitempty" toml:"note,omitempty" msgpack:"note,omitempty" cbor:"note,omitempty"`
}

type Item struct {
	SKU   string `json:"sku" yaml:"sku" toml:"sku" msgpack:"sku" cbor:"sku"`
	Qty   int    `json:"qty" yaml:"qty" toml:"qty" msgpack:"qty" cbor:"qty"`
	Cents int64  `json:"cents" yaml:"cents" toml:"cents" msgpack:"cents" cbor:"cents"`
}

// sample is placed at 09:30:00.25, so a format that drops fractions
// of a second shows up in the round trip.
var sample = Order{
	ID:       1042,
	Customer: "Ada Lovelace",
	Items:    []Item{{SKU: "BK-1", Qty: 2, Cents: 1250}, {SKU: "PEN-9", Qty: 1, Cents: 300}},
	Placed:   time.Date(2026, 11, 28, 9, 30, 0, 250_000_000, time.UTC),
	Paid:     true,
}
