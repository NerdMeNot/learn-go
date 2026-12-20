// The order through github.com/BurntSushi/toml.
package main

import (
	"bytes"
	"fmt"
	"reflect"

	"github.com/BurntSushi/toml"
)

func main() {
	var buf bytes.Buffer
	if err := toml.NewEncoder(&buf).Encode(sample); err != nil {
		panic(err)
	}
	fmt.Printf("%d bytes:\n%s", buf.Len(), buf.Bytes())

	var back Order
	if _, err := toml.Decode(buf.String(), &back); err != nil {
		panic(err)
	}
	fmt.Println("round trip equal:", reflect.DeepEqual(back, sample))

	// A config file a person typed.
	typed := "id = 7\ncustmer = \"Eve\"\n"
	var o Order
	md, err := toml.Decode(typed, &o)
	fmt.Printf("\nDecode: customer=%q err=%v\n", o.Customer, err)
	fmt.Println("keys not decoded:", md.Undecoded())

	// TOML has types of its own: a string is quoted, a date is not.
	var m map[string]any
	if _, err := toml.Decode("version = \"1.10\"\nzip = \"01234\"\nday = 2026-11-28\n", &m); err != nil {
		panic(err)
	}
	for _, k := range []string{"version", "zip", "day"} {
		fmt.Printf("%s: %v (%T)\n", k, m[k], m[k])
	}
	_, err = toml.Decode("zip = 01234\n", &m)
	fmt.Println("zip = 01234:", err)
}
