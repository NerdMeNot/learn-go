// Command bite3 shows three readers looking at a body with the same key twice.
package main

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"fmt"

	"github.com/tidwall/gjson"
)

type request struct {
	Role string `json:"role"`
}

func main() {
	body := []byte(`{"user":"mallory","role":"viewer","role":"admin"}`)

	fmt.Println("gjson:           ", gjson.GetBytes(body, "role"))

	var v1 request
	err := json.Unmarshal(body, &v1)
	fmt.Println("encoding/json:   ", v1.Role, err)

	var v2 request
	fmt.Println("encoding/json/v2:", jsonv2.Unmarshal(body, &v2))
}
