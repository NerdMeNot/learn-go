package main

import "fmt"

func main() {
	// The Go way: comma ok tells "missing" apart from a stored zero (TryGetValue).
	ages := map[string]int{"ana": 31}
	if age, ok := ages["bo"]; ok {
		fmt.Println("bo:", age)
	} else {
		fmt.Println("no bo")
	}

	// make the map before writing to it.
	counts := make(map[string]int)
	counts["x"] = 1
	fmt.Println(counts)
}
