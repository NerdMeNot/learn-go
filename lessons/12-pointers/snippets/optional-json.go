package main

import (
	"encoding/json"
	"fmt"
)

type Patch struct {
	Name *string `json:"name,omitempty"`
	Age  *int    `json:"age,omitempty"`
}

func show(label, in string) {
	var p Patch
	if err := json.Unmarshal([]byte(in), &p); err != nil {
		fmt.Println(label, "error:", err)
		return
	}
	if p.Age == nil {
		fmt.Println(label, "age: not given")
	} else {
		fmt.Println(label, "age:", *p.Age)
	}
}

func main() {
	show("{}         ", `{}`)
	show(`{"age":0}  `, `{"age":0}`)

	out, _ := json.Marshal(Patch{Age: new(30)})
	fmt.Println("encoded:", string(out))
}
