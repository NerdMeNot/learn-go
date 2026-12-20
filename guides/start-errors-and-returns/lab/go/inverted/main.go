// Mistake: err == nil where err != nil was meant.
package main

import (
	"fmt"
	"strconv"
)

func parseAge(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err == nil {
		return 0, fmt.Errorf("parse age %q: %w", s, err)
	}
	return n, nil
}

func main() {
	for _, s := range []string{"31", "thirty"} {
		age, err := parseAge(s)
		fmt.Printf("%q: age %d, err %v\n", s, age, err)
	}
}
