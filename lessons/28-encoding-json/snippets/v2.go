package main

import (
	jsonv1 "encoding/json"
	"encoding/json/v2"
	"fmt"
)

type User struct {
	Name string   `json:"name"`
	Age  int      `json:"age,omitempty"`
	Tags []string `json:"tags"`
}

func main() {
	u := User{Name: "Ana"}
	a, _ := jsonv1.Marshal(u)
	b, _ := json.Marshal(u)
	fmt.Println("v1 encode:", string(a))
	fmt.Println("v2 encode:", string(b))

	in := []byte(`{"NAME": "Bo"}`)
	var u1, u2 User
	jsonv1.Unmarshal(in, &u1)
	json.Unmarshal(in, &u2)
	fmt.Printf("v1 decode %s: %+v\n", in, u1)
	fmt.Printf("v2 decode %s: %+v\n", in, u2)

	dup := []byte(`{"name": "Bo", "name": "Cy"}`)
	fmt.Println("v1 duplicate:", jsonv1.Unmarshal(dup, &u1))
	fmt.Println("v2 duplicate:", json.Unmarshal(dup, &u2))

	extra := []byte(`{"name": "Bo", "admin": true}`)
	fmt.Println("v2 unknown:  ", json.Unmarshal(extra, &u2))
	fmt.Println("v2 rejecting:", json.Unmarshal(extra, &u2, json.RejectUnknownMembers(true)))

	bad := []byte("{\"name\": \"B\xffo\"}") // \xff is not valid UTF-8
	fmt.Println("v1 bad UTF-8:", jsonv1.Unmarshal(bad, &u1), u1.Name)
	fmt.Println("v2 bad UTF-8:", json.Unmarshal(bad, &u2))
}
