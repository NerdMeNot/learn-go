// An xid.ID nobody set: what it prints, what JSON does with it, and what comes back.
package main

import (
	"encoding/json"
	"fmt"

	"github.com/rs/xid"
)

type Category struct {
	ID     xid.ID  `json:"id"`
	Parent xid.ID  `json:"parent,omitempty"`
	Maybe  *xid.ID `json:"maybe,omitempty"`
}

func main() {
	root := Category{ID: xid.New()}
	b, _ := json.Marshal(root)
	fmt.Println("JSON:       ", string(b))

	var none xid.ID
	text, _ := none.MarshalText()
	fmt.Println("String():   ", none)
	fmt.Println("MarshalText:", string(text))
	fmt.Println("IsNil:      ", none.IsNil())

	back, err := xid.FromString(none.String())
	fmt.Println("FromString of that:", back.IsNil(), err)

	var c Category
	err = json.Unmarshal([]byte(`{"parent":null}`), &c)
	fmt.Println(`decode "parent":null  `, err)
	err = json.Unmarshal([]byte(`{"parent":""}`), &c)
	fmt.Println(`decode "parent":""    `, err)
}
