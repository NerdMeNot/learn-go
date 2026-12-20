// The Go way: return the interface type, so "nothing" is a nil interface,
// or return (value, ok).
package main

import "fmt"

type Shape interface{ Area() float64 }

type Square struct{ Side float64 }

func (s *Square) Area() float64 { return s.Side * s.Side }

func find(name string) (Shape, bool) {
	if name == "unit" {
		return &Square{Side: 1}, true
	}
	return nil, false
}

func main() {
	s, ok := find("big")
	fmt.Println("found:", ok, "s == nil:", s == nil)
	if s, ok := find("unit"); ok {
		fmt.Println("area", s.Area())
	}
}
