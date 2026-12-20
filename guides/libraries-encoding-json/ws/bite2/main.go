// A large ID decoded without a struct.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
)

const in = `{"id": 9007199254740993}`

func main() {
	var loose map[string]any
	if err := json.Unmarshal([]byte(in), &loose); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("sent:       %s\n", in)
	fmt.Printf("any:        %T %.0f\n", loose["id"], loose["id"])

	// UseNumber keeps the digits as text until you ask for a type.
	var exact map[string]any
	dec := json.NewDecoder(strings.NewReader(in))
	dec.UseNumber()
	if err := dec.Decode(&exact); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("UseNumber:  %T %v\n", exact["id"], exact["id"])
}
