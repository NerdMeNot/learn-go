// The order through github.com/goccy/go-json, imported under the name
// the code already uses for encoding/json.
package main

import (
	"fmt"
	"reflect"

	json "github.com/goccy/go-json"
)

func main() {
	b, err := json.Marshal(sample)
	if err != nil {
		panic(err)
	}
	fmt.Printf("goccy/go-json, %d bytes:\n%s\n", len(b), b)

	var back Order
	if err := json.Unmarshal(b, &back); err != nil {
		panic(err)
	}
	fmt.Println("round trip equal:", reflect.DeepEqual(back, sample))

	in := []byte(`{"id": 1, "id": 2, "Customer": "Bob", "custmer": "Eve"}`)
	var o Order
	err = json.Unmarshal(in, &o)
	fmt.Printf("\nid=%d customer=%q err=%v\n", o.ID, o.Customer, err)

	fmt.Println(string(must(json.Marshal(map[string]string{"html": "<b>Tom & Jerry</b>"}))))
}

func must(b []byte, err error) []byte {
	if err != nil {
		panic(err)
	}
	return b
}
