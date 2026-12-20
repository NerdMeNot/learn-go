package main

import (
	"fmt"
	"log"

	"github.com/valyala/fastjson"
)

func main() {
	var p fastjson.Parser
	v, err := p.Parse(`{"amount": "500", "qty": 2.5}`)
	if err != nil {
		log.Fatal(err)
	}

	for _, key := range []string{"amount", "qty", "discount"} {
		fmt.Printf("GetInt(%q) = %d\n", key, v.GetInt(key))
	}

	fmt.Println()
	for _, key := range []string{"amount", "qty", "discount"} {
		field := v.Get(key)
		if field == nil { // Int() on a missing field would panic
			fmt.Println(key, "is missing")
			continue
		}
		n, err := field.Int()
		fmt.Println(key, n, err)
	}
}
