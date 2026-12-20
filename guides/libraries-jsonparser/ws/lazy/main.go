// Command lazy asks for values from two bodies that were cut off halfway.
package main

import (
	"fmt"

	"github.com/buger/jsonparser"
)

func main() {
	full := `{"order_id":"A7","total":1250,"paid":true}`

	for _, cut := range []string{full[:32], full[:27]} {
		total, err := jsonparser.GetInt([]byte(cut), "total")
		fmt.Printf("%-33s total=%d err=%v\n", cut, total, err)
	}
}
