// A KSUID field in a struct, before the ID exists and when a client sends an empty one.
package main

import (
	"encoding/json"
	"fmt"

	"github.com/segmentio/ksuid"
)

type Order struct {
	ID    ksuid.KSUID `json:"id,omitempty"`
	Total int         `json:"total"`
}

func main() {
	var o Order
	o.Total = 12

	out, _ := json.Marshal(o)
	fmt.Println("marshal, no ID yet:", string(out))
	fmt.Println("IsNil:", o.ID.IsNil())

	err := json.Unmarshal([]byte(`{"id": "", "total": 12}`), &o)
	fmt.Println(`unmarshal {"id": ""}:`, err)

	err = json.Unmarshal([]byte(`{"total": 12}`), &o)
	fmt.Println("unmarshal with no id at all:", err)
}
