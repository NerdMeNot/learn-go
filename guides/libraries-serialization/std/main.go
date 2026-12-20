// The order through encoding/json and encoding/json/v2, both in the
// standard library since Go 1.27.
package main

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"fmt"
	"reflect"
)

func main() {
	b, err := json.Marshal(sample)
	if err != nil {
		panic(err)
	}
	fmt.Printf("encoding/json, %d bytes:\n%s\n", len(b), b)

	var back Order
	if err := json.Unmarshal(b, &back); err != nil {
		panic(err)
	}
	fmt.Println("round trip equal:", reflect.DeepEqual(back, sample))

	// An order with no items: the same value, two answers.
	empty := Order{ID: 7}
	v1, _ := json.Marshal(empty)
	v2, _ := jsonv2.Marshal(empty)
	fmt.Printf("\nno items, v1: %s\nno items, v2: %s\n", v1, v2)

	// Input another system wrote: the same key twice, a key in another
	// case, a misspelt key.
	in := []byte(`{"id": 1, "id": 2, "Customer": "Bob", "custmer": "Eve"}`)
	var o1, o2 Order
	err1 := json.Unmarshal(in, &o1)
	err2 := jsonv2.Unmarshal(in, &o2)
	fmt.Printf("\nv1: id=%d customer=%q err=%v\n", o1.ID, o1.Customer, err1)
	fmt.Printf("v2: id=%d customer=%q err=%v\n", o2.ID, o2.Customer, err2)

	// v2 can refuse the misspelt key too.
	var o3 Order
	err3 := jsonv2.Unmarshal([]byte(`{"id": 1, "custmer": "Eve"}`), &o3, jsonv2.RejectUnknownMembers(true))
	fmt.Println("v2, RejectUnknownMembers:", err3)
}
