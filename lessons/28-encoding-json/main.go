package main

import (
	"encoding/json"
	"fmt"
)

type User struct {
	Name  string   `json:"name"`
	Age   int      `json:"age"`
	Email string   `json:"email,omitempty"`
	Tags  []string `json:"tags"`
}

func main() {
	body := []byte(`{"name": "Ana", "age": 30, "tags": ["admin", "dev"]}`)

	var u User
	if err := json.Unmarshal(body, &u); err != nil {
		fmt.Println("bad JSON:", err)
		return
	}
	fmt.Printf("decoded: %+v\n", u)
	fmt.Println("next year:", u.Age+1)

	u.Age++
	out, err := json.Marshal(u)
	if err != nil {
		fmt.Println("cannot encode:", err)
		return
	}
	fmt.Println("encoded:", string(out))
}
