// The order through github.com/fxamacker/cbor/v2.
package main

import (
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/fxamacker/cbor/v2"
)

func main() {
	b, err := cbor.Marshal(sample)
	if err != nil {
		panic(err)
	}
	j, _ := json.Marshal(sample)
	fmt.Printf("CBOR: %d bytes (JSON: %d)\n", len(b), len(j))

	var back Order
	if err := cbor.Unmarshal(b, &back); err != nil {
		panic(err)
	}
	fmt.Println("round trip equal:", reflect.DeepEqual(back, sample))
	fmt.Println("placed:", sample.Placed, "->", back.Placed)

	// The same bytes without a struct to decode into.
	var v any
	if err := cbor.Unmarshal(b, &v); err != nil {
		panic(err)
	}
	m := v.(map[any]any)
	fmt.Printf("%T, id: %v (%T)\n", v, m["id"], m["id"])

	// Options that keep the time and give JSON-shaped maps.
	enc, err := cbor.EncOptions{Time: cbor.TimeRFC3339Nano}.EncMode()
	if err != nil {
		panic(err)
	}
	dec, err := cbor.DecOptions{DefaultMapType: reflect.TypeFor[map[string]any]()}.DecMode()
	if err != nil {
		panic(err)
	}
	b, err = enc.Marshal(sample)
	if err != nil {
		panic(err)
	}
	back = Order{}
	if err := dec.Unmarshal(b, &back); err != nil {
		panic(err)
	}
	fmt.Printf("\nTimeRFC3339Nano: %d bytes, round trip equal: %v\n", len(b), reflect.DeepEqual(back, sample))
	v = nil
	if err := dec.Unmarshal(b, &v); err != nil {
		panic(err)
	}
	fmt.Printf("DefaultMapType: %T\n", v)
}
