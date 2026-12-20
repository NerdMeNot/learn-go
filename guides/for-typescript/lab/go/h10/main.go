// The TypeScript habit: an object's keys are what you wrote.
package main

import (
	"encoding/json"
	"fmt"
)

type user struct {
	name string
	age  int
}

type User struct {
	Name string
	Age  int
}

func main() {
	a, _ := json.Marshal(user{name: "ana", age: 30})
	fmt.Println(string(a))
	b, _ := json.Marshal(User{Name: "ana", Age: 30})
	fmt.Println(string(b))
}
