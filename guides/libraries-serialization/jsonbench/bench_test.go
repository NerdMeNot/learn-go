// Marshal and Unmarshal of the same orders with four JSON packages.
// Run with: go test -bench . -benchmem
package main

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"testing"

	"github.com/bytedance/sonic"
	gojson "github.com/goccy/go-json"
)

type codec struct {
	name      string
	marshal   func(any) ([]byte, error)
	unmarshal func([]byte, any) error
}

var codecs = []codec{
	{"std", json.Marshal, json.Unmarshal},
	{"v2", func(v any) ([]byte, error) { return jsonv2.Marshal(v) }, func(b []byte, v any) error { return jsonv2.Unmarshal(b, v) }},
	{"goccy", gojson.Marshal, gojson.Unmarshal},
	{"sonic", sonic.Marshal, sonic.Unmarshal},
}

func BenchmarkMarshal(b *testing.B) {
	for _, c := range codecs {
		b.Run(c.name, func(b *testing.B) {
			for b.Loop() {
				if _, err := c.marshal(batch); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkUnmarshal(b *testing.B) {
	data, err := json.Marshal(batch)
	if err != nil {
		b.Fatal(err)
	}
	for _, c := range codecs {
		b.Run(c.name, func(b *testing.B) {
			b.SetBytes(int64(len(data)))
			for b.Loop() {
				var out []Order
				if err := c.unmarshal(data, &out); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// items has the same 400 items as batch, without the orders around them:
// strings and integers only, no time.Time.
var items = func() []Item {
	var out []Item
	for _, o := range batch {
		out = append(out, o.Items...)
	}
	return out
}()

func BenchmarkMarshalItems(b *testing.B) {
	for _, c := range codecs {
		b.Run(c.name, func(b *testing.B) {
			for b.Loop() {
				if _, err := c.marshal(items); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
