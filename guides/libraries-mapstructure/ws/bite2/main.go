package main

import (
	"fmt"

	"github.com/go-viper/mapstructure/v2"
)

type Limits struct {
	Retries int
	Level   int8
	Port    uint16
}

type Size struct {
	Bytes uint
	Count int
}

func main() {
	// Numbers that don't fit the field.
	var l Limits
	err := mapstructure.Decode(map[string]any{
		"retries": 3.9,
		"level":   300,
		"port":    70000,
	}, &l)
	fmt.Printf("Decode:     %+v  err=%v\n", l, err)

	// The same kind of input, as strings and as a negative number.
	var s Size
	err = mapstructure.Decode(map[string]any{"bytes": -1, "count": "12"}, &s)
	fmt.Printf("Decode:     %+v  err=%v\n", s, err)

	// Weak mode: more forgiving.
	var w Size
	err = mapstructure.WeakDecode(map[string]any{"bytes": -1, "count": ""}, &w)
	fmt.Printf("WeakDecode: %+v  err=%v\n", w, err)
}
