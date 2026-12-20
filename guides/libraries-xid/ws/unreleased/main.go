// Two decoding paths at v1.6.0: Scan with raw bytes, and JSON that is not a string.
package main

import (
	"encoding/json"
	"fmt"

	"github.com/rs/xid"
)

func main() {
	id := xid.New()

	// database/sql calls Scan with whatever the driver hands back. We call it directly.
	fmt.Println("Scan, the way database/sql would call it:")
	cases := []struct {
		what string
		v    any
	}{
		{"a string (a text column)", id.String()},
		{"the 20 characters as []byte", []byte(id.String())},
		{"the 12 raw bytes (a binary column)", id.Bytes()},
	}
	for _, c := range cases {
		var got xid.ID
		err := got.Scan(c.v)
		fmt.Printf("  %-36s err=%v same=%v\n", c.what, err, got == id)
	}
	v, _ := id.Value()
	fmt.Printf("  Value() gives a %T: %v\n", v, v)

	// The test inputs the maintainers later wrote for the fix. Both are valid JSON.
	fmt.Println("\nJSON that is not a string:")
	for _, in := range []string{
		`"` + id.String() + `"`,
		`1111111111111111111101`,
		`[11111111111111111110]`,
	} {
		got := id
		err := json.Unmarshal([]byte(in), &got)
		fmt.Printf("  %-26s err=%v  id now %v\n", in, err, got)
	}
}
