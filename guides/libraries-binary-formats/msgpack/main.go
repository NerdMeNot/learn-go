// The order through github.com/vmihailenco/msgpack/v5.
package main

import (
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/vmihailenco/msgpack/v5"
)

func main() {
	b, err := msgpack.Marshal(sample)
	if err != nil {
		panic(err)
	}
	j, _ := json.Marshal(sample)
	fmt.Printf("msgpack: %d bytes (JSON: %d)\n", len(b), len(j))

	var back Order
	if err := msgpack.Unmarshal(b, &back); err != nil {
		panic(err)
	}
	fmt.Println("round trip equal:", reflect.DeepEqual(back, sample))
	fmt.Println("placed:", sample.Placed, "->", back.Placed)
	fmt.Println("same instant:", back.Placed.Equal(sample.Placed), "| location:", back.Placed.Location())

	// The same bytes without a struct to decode into.
	var m map[string]any
	if err := msgpack.Unmarshal(b, &m); err != nil {
		panic(err)
	}
	item := m["items"].([]any)[0].(map[string]any)
	fmt.Printf("id: %v (%T), qty: %v (%T), cents: %v (%T)\n", m["id"], m["id"], item["qty"], item["qty"], item["cents"], item["cents"])
	fmt.Println(`m["id"] == 1042:`, m["id"] == 1042, `| m["id"] == int64(1042):`, m["id"] == int64(1042))
}
