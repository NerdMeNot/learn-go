// The order through go.yaml.in/yaml/v4 and its new Load and Dump API.
package main

import (
	"fmt"
	"reflect"

	"go.yaml.in/yaml/v4"
)

func main() {
	b, err := yaml.Dump(sample)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%d bytes:\n%s", len(b), b)

	var back Order
	if err := yaml.Load(b, &back); err != nil {
		panic(err)
	}
	fmt.Println("round trip equal:", reflect.DeepEqual(back, sample))

	// A config file a person typed.
	typed := []byte("id: 7\ncustmer: Eve\n")
	var o Order
	err = yaml.Load(typed, &o)
	fmt.Printf("\nLoad: customer=%q err=%v\n", o.Customer, err)
	fmt.Println("WithKnownFields():", yaml.Load(typed, &o, yaml.WithKnownFields()))

	// Values that look like something else.
	var m map[string]any
	if err := yaml.Load([]byte("version: 1.10\ncountry: no\nzip: 01234\n"), &m); err != nil {
		panic(err)
	}
	for _, k := range []string{"version", "country", "zip"} {
		fmt.Printf("%s: %v (%T)\n", k, m[k], m[k])
	}
	flags := struct{ Country bool }{Country: true}
	err = yaml.Load([]byte("country: no\n"), &flags)
	fmt.Printf("country: no into a bool: %v err=%v\n", flags.Country, err)
}
