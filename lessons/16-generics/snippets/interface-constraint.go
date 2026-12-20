package main

import (
	"fmt"
	"strings"
)

type Celsius float64

func (c Celsius) String() string { return fmt.Sprintf("%.1f°C", float64(c)) }

// JoinAll takes a slice of any type that has a String method.
func JoinAll[T fmt.Stringer](xs []T) string {
	parts := make([]string, len(xs))
	for i, x := range xs {
		parts[i] = x.String()
	}
	return strings.Join(parts, ", ")
}

// Hottest also uses the constraint, and returns the caller's own type.
func Hottest[T interface {
	~float64
	fmt.Stringer
}](xs []T) T {
	best := xs[0]
	for _, x := range xs[1:] {
		best = max(best, x)
	}
	return best
}

func main() {
	temps := []Celsius{21.5, 19, 23.5}
	fmt.Println("all:", JoinAll(temps))
	h := Hottest(temps)
	fmt.Printf("hottest: %v (type %T)\n", h, h)
}
