// The Java habit: a method returns null, and the caller checks for null.
package main

import "fmt"

type Shape interface{ Area() float64 }

type Square struct{ Side float64 }

func (s *Square) Area() float64 { return s.Side * s.Side }

func find(name string) *Square {
	if name == "unit" {
		return &Square{Side: 1}
	}
	return nil
}

func main() {
	var s Shape = find("big")
	fmt.Println("s == nil:", s == nil)
	if s != nil {
		fmt.Println("area", s.Area())
	}
}
