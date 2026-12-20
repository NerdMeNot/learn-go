package main

import (
	"fmt"
	"log"

	"github.com/go-viper/mapstructure/v2"
)

type Settings struct {
	Port        int
	ReadTimeout int
	Debug       bool
}

type Base struct {
	ID int
}

type Nested struct {
	Base
}

type Flat struct {
	Base `mapstructure:",squash"`
}

func main() {
	// A typo, a snake_case key, and a key in capitals.
	input := map[string]any{"prt": 8080, "read_timeout": 30, "DEBUG": true}

	var plain Settings
	err := mapstructure.Decode(input, &plain)
	fmt.Printf("plain:       %+v  err=%v\n", plain, err)

	var strict Settings
	dec, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
		ErrorUnused: true,
		Result:      &strict,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("ErrorUnused: %+v  err=%v\n", strict, dec.Decode(input))

	var unset Settings
	dec, err = mapstructure.NewDecoder(&mapstructure.DecoderConfig{
		ErrorUnset: true,
		Result:     &unset,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("ErrorUnset:  %+v  err=%v\n", unset, dec.Decode(input))

	// An embedded struct, with a flat input.
	flat := map[string]any{"id": 7}
	var n Nested
	err = mapstructure.Decode(flat, &n)
	fmt.Printf("\nembedded:    %+v  err=%v\n", n, err)
	var f Flat
	err = mapstructure.Decode(flat, &f)
	fmt.Printf("squash:      %+v  err=%v\n", f, err)
}
