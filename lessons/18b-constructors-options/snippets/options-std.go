package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
)

func main() {
	stock := map[string]int{"pen": 12, "mug": 0, "cup": 4}

	// encoding/json/v2 takes options as trailing arguments.
	b, _ := json.Marshal(stock)
	fmt.Println("no options:", string(b))

	b, _ = json.Marshal(stock, json.Deterministic(true), jsontext.WithIndent("  "))
	fmt.Println("two options:", string(b))
}
