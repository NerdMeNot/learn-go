// Command bite2 reads three required fields with EachKey. One isn't there.
package main

import (
	"fmt"

	"github.com/buger/jsonparser"
)

func main() {
	payment := []byte(`{"user":"ada","amount":500}`)
	paths := [][]string{{"user"}, {"amount"}, {"currency"}}

	seen := make([]bool, len(paths))
	jsonparser.EachKey(payment, func(i int, value []byte, _ jsonparser.ValueType, err error) {
		fmt.Printf("callback: %s = %s, err=%v\n", paths[i][0], value, err)
		seen[i] = err == nil
	}, paths...)

	// Nothing above mentioned currency, so check the list yourself.
	for i, ok := range seen {
		if !ok {
			fmt.Println("missing: ", paths[i][0])
		}
	}
}
