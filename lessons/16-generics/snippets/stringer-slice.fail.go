package main

import (
	"fmt"
	"strings"
)

type Celsius float64

func (c Celsius) String() string { return fmt.Sprintf("%.1f°C", float64(c)) }

// JoinAll without generics: a slice of the interface type.
func JoinAll(xs []fmt.Stringer) string {
	parts := make([]string, len(xs))
	for i, x := range xs {
		parts[i] = x.String()
	}
	return strings.Join(parts, ", ")
}

func main() {
	temps := []Celsius{21.5, 19, 23.25}
	fmt.Println(JoinAll(temps)) // a []Celsius is not a []fmt.Stringer
}
