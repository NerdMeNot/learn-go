// A value stored through an interface.
package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
)

type Shape interface{ Area() float64 }

type Square struct{ Side float64 }

func (s Square) Area() float64 { return s.Side * s.Side }

type Drawing struct{ Shape Shape }

func send() {
	var wire bytes.Buffer
	if err := gob.NewEncoder(&wire).Encode(Drawing{Square{3}}); err != nil {
		fmt.Println("encode:", err)
		return
	}
	var back Drawing
	if err := gob.NewDecoder(&wire).Decode(&back); err != nil {
		fmt.Println("decode:", err)
		return
	}
	fmt.Printf("decoded %T, area %v\n", back.Shape, back.Shape.Area())
}

func main() {
	send()

	// Tell gob which concrete types can turn up, once, at start-up.
	gob.Register(Square{})
	send()
}
