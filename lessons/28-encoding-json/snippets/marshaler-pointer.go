package main

import (
	"encoding/json"
	"fmt"
)

type Secret string

// A pointer receiver: only a *Secret has this method.
func (s *Secret) MarshalJSON() ([]byte, error) {
	return json.Marshal("***")
}

type Login struct {
	User     string `json:"user"`
	Password Secret `json:"password"`
}

func main() {
	l := Login{User: "ana", Password: "hunter2"}

	byValue, _ := json.Marshal(l)
	fmt.Println("value:  ", string(byValue))

	byPointer, _ := json.Marshal(&l)
	fmt.Println("pointer:", string(byPointer))
}
