// The Go way: exported fields (capital letters), and tags for the JSON names.
package main

import (
	"encoding/json"
	"fmt"
)

type User struct {
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Email string `json:"email,omitempty"`
}

func main() {
	b, err := json.Marshal(User{Name: "ana", Age: 30})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(b))
}
