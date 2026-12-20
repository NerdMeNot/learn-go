// A customer name that arrived from a Latin-1 spreadsheet: the é is one byte, 0xE9,
// which is not valid UTF-8. Encode it three ways and hand each result to a strict reader.
package main

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"fmt"
	"unicode/utf8"

	"github.com/bytedance/sonic"
)

type customer struct {
	Name string `json:"name"`
}

func main() {
	c := customer{Name: "Ren\xe9e"}

	for _, e := range []struct {
		name    string
		marshal func(any) ([]byte, error)
	}{
		{"encoding/json", json.Marshal},
		{"sonic.Marshal", sonic.Marshal},
		{"sonic.ConfigStd.Marshal", sonic.ConfigStd.Marshal},
	} {
		out, err := e.marshal(c)
		fmt.Printf("%s\n  returned error: %v\n  output is valid UTF-8: %v\n", e.name, err, utf8.Valid(out))

		var back customer
		if err := jsonv2.Unmarshal(out, &back); err != nil {
			fmt.Printf("  encoding/json/v2 reading it: %v\n\n", err)
		} else {
			fmt.Printf("  encoding/json/v2 reading it: ok, name is %q\n\n", back.Name)
		}
	}
}
