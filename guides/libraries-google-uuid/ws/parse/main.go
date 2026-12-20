// The same strings through google/uuid's Parse, its Validate, and the standard library's Parse.
package main

import (
	"fmt"
	"uuid"

	guuid "github.com/google/uuid"
)

func main() {
	inputs := []struct{ label, s string }{
		{"a normal UUID", "550e8400-e29b-41d4-a716-446655440000"},
		{"upper case", "550E8400-E29B-41D4-A716-446655440000"},
		{"no dashes", "550e8400e29b41d4a716446655440000"},
		{"in braces", "{550e8400-e29b-41d4-a716-446655440000}"},
		{"wrong brackets", "(550e8400-e29b-41d4-a716-446655440000]"},
		{"empty string", ""},
		{"all f's", "ffffffff-ffff-ffff-ffff-ffffffffffff"},
		{"one letter too far", "550e8400-e29b-41d4-a716-44665544000g"},
	}

	for _, in := range inputs {
		fmt.Println(in.label)

		id, err := guuid.Parse(in.s)
		if err != nil {
			fmt.Println("  google Parse:    error:", err)
		} else {
			fmt.Printf("  google Parse:    %s (version %d)\n", id, id.Version())
		}
		fmt.Println("  google Validate:", guuid.Validate(in.s))

		sid, err := uuid.Parse(in.s)
		if err != nil {
			fmt.Println("  standard Parse:  error:", err)
		} else {
			fmt.Printf("  standard Parse:  %s\n", sid)
		}
	}

	a, _ := guuid.Parse("550E8400-E29B-41D4-A716-446655440000")
	b, _ := guuid.Parse("550e8400-e29b-41d4-a716-446655440000")
	fmt.Println("\nsame UUID?", a == b)
	fmt.Println("same strings?", "550E8400-E29B-41D4-A716-446655440000" == "550e8400-e29b-41d4-a716-446655440000")
}
