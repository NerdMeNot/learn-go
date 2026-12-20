// The order through github.com/pelletier/go-toml/v2.
package main

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

func main() {
	b, err := toml.Marshal(sample)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%d bytes:\n%s", len(b), b)

	var back Order
	if err := toml.Unmarshal(b, &back); err != nil {
		panic(err)
	}
	fmt.Println("round trip equal:", reflect.DeepEqual(back, sample))

	// A config file a person typed.
	typed := "id = 7\ncustmer = \"Eve\"\n"
	var o Order
	err = toml.Unmarshal([]byte(typed), &o)
	fmt.Printf("\nUnmarshal: customer=%q err=%v\n", o.Customer, err)
	dec := toml.NewDecoder(strings.NewReader(typed))
	dec.DisallowUnknownFields()
	err = dec.Decode(&o)
	fmt.Println("DisallowUnknownFields:", err)
	var strict *toml.StrictMissingError
	if errors.As(err, &strict) {
		fmt.Println(strict.String())
	}

	var m map[string]any
	if err := toml.Unmarshal([]byte("version = \"1.10\"\nzip = \"01234\"\nday = 2026-11-28\n"), &m); err != nil {
		panic(err)
	}
	for _, k := range []string{"version", "zip", "day"} {
		fmt.Printf("%s: %v (%T)\n", k, m[k], m[k])
	}
	err = toml.Unmarshal([]byte("zip = 01234\n"), &m)
	fmt.Println("zip = 01234:", err)
}
