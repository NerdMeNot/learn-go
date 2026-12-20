// The order through go.yaml.in/yaml/v3.
package main

import (
	"bytes"
	"fmt"
	"reflect"

	"go.yaml.in/yaml/v3"
)

func main() {
	b, err := yaml.Marshal(sample)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%d bytes:\n%s", len(b), b)

	var back Order
	if err := yaml.Unmarshal(b, &back); err != nil {
		panic(err)
	}
	fmt.Println("round trip equal:", reflect.DeepEqual(back, sample))

	// A config file a person typed.
	typed := []byte("id: 7\ncustmer: Eve\n")
	var o Order
	err = yaml.Unmarshal(typed, &o)
	fmt.Printf("\nUnmarshal: customer=%q err=%v\n", o.Customer, err)
	dec := yaml.NewDecoder(bytes.NewReader(typed))
	dec.KnownFields(true)
	fmt.Println("KnownFields(true):", dec.Decode(&o))

	// Values that look like something else.
	var m map[string]any
	if err := yaml.Unmarshal([]byte("version: 1.10\ncountry: no\nzip: 01234\n"), &m); err != nil {
		panic(err)
	}
	for _, k := range []string{"version", "country", "zip"} {
		fmt.Printf("%s: %v (%T)\n", k, m[k], m[k])
	}
	flags := struct{ Country bool }{Country: true}
	err = yaml.Unmarshal([]byte("country: no\n"), &flags)
	fmt.Printf("country: no into a bool: %v err=%v\n", flags.Country, err)
}
