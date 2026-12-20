// Command bite3 changes a name, first with Set and then with SetString.
package main

import (
	"encoding/json"
	"fmt"

	"github.com/buger/jsonparser"
)

func main() {
	user := func() []byte { return []byte(`{"name":"ada"}`) }

	out, err := jsonparser.Set(user(), []byte("grace"), "name")
	fmt.Printf("Set:       %s err=%v valid=%t\n", out, err, json.Valid(out))

	out, err = jsonparser.SetString(user(), "grace", "name")
	fmt.Printf("SetString: %s err=%v valid=%t\n", out, err, json.Valid(out))
}
