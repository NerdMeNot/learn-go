package main

import "fmt"

func main() {
	// A struct type with no name, for a value used in one place.
	server := struct {
		Host string
		Port int
	}{"localhost", 8080}
	fmt.Printf("server: %+v\n", server)

	// The usual place: a table of test cases.
	cases := []struct {
		in   string
		want int
	}{
		{"", 0},
		{"go", 2},
		{"héllo", 6}, // len counts bytes, and é is two
	}
	for _, c := range cases {
		fmt.Printf("len(%q) == %d: %v\n", c.in, c.want, len(c.in) == c.want)
	}
}
