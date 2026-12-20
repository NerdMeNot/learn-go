package main

import (
	"fmt"
	"strconv"
)

// Setter is anything that can parse itself from text.
type Setter interface {
	Set(s string) error
}

type Celsius float64

// Set has a pointer receiver: it changes the Celsius it is called on.
func (c *Celsius) Set(s string) error {
	v, err := strconv.ParseFloat(s, 64)
	*c = Celsius(v)
	return err
}

// ParseAll makes one T per string and lets each parse itself.
func ParseAll[T Setter](xs []string) ([]T, error) {
	out := make([]T, len(xs))
	for i, s := range xs {
		if err := out[i].Set(s); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func main() {
	// ParseAll[Celsius] does not build: "Celsius does not satisfy Setter
	// (method Set has pointer receiver)". *Celsius does satisfy it.
	temps, err := ParseAll[*Celsius]([]string{"21.5", "19"})
	fmt.Println(temps, err)
}
