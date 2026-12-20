// Command bite1 reads a request body that was cut off halfway.
package main

import (
	"encoding/json"
	"fmt"

	"github.com/tidwall/gjson"
)

func main() {
	full := `{"order_id":"A7","total":1250,"paid":true}`
	cut := full[:27] // the rest never arrived

	fmt.Println("received:     ", cut)
	fmt.Println("gjson total:  ", gjson.Get(cut, "total").Int())
	fmt.Println("gjson.Valid:  ", gjson.Valid(cut))

	var v map[string]any
	fmt.Println("encoding/json:", json.Unmarshal([]byte(cut), &v))
}
