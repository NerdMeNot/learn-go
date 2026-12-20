// A config file with a typo in it, decoded two ways.
package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

type Config struct {
	Port int `json:"port"`
}

func main() {
	for _, in := range []string{`{"prot": 9000}`, `{"PORT": 9000}`} {
		cfg := Config{Port: 8080}
		err := json.Unmarshal([]byte(in), &cfg)
		fmt.Printf("%s -> port %d, error: %v\n", in, cfg.Port, err)
	}

	// A Decoder can be told to refuse keys the struct doesn't have.
	cfg := Config{Port: 8080}
	dec := json.NewDecoder(strings.NewReader(`{"prot": 9000}`))
	dec.DisallowUnknownFields()
	fmt.Println("strict:", dec.Decode(&cfg))
}
