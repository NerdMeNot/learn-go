package main

import (
	"encoding/json"
	"fmt"

	"github.com/valyala/fastjson"
)

func main() {
	for _, c := range []struct{ key, in string }{
		{"price", `{"price": 1.2.3}`},
		{"price", `{"price": "\q"}`},
		{"role", `{"role": "user", "role": "admin"}`},
	} {
		fmt.Println("input:        ", c.in)

		var p fastjson.Parser
		v, err := p.Parse(c.in)
		if err != nil {
			fmt.Println("Parse:        ", err)
		} else {
			fmt.Printf("Parse:         %s=%s err=<nil>\n", c.key, v.Get(c.key))
		}
		fmt.Println("Validate:     ", fastjson.Validate(c.in))

		var m map[string]any
		err = json.Unmarshal([]byte(c.in), &m)
		fmt.Println("encoding/json:", m, err)
		fmt.Println()
	}
}
