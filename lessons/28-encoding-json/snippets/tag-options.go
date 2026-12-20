package main

import (
	"encoding/json"
	"fmt"
)

type Account struct {
	ID       int64  `json:"id,string"`          // written as a JSON string: "id":"..."
	Name     string `json:"name"`               // renamed
	Nickname string `json:"nickname,omitempty"` // left out when ""
	Password string `json:"-"`                  // never encoded or decoded
	Country  string // no tag: the field name, "Country"
}

func main() {
	a := Account{ID: 9007199254740993, Name: "Ana", Password: "hunter2", Country: "PT"}
	out, err := json.Marshal(a)
	if err != nil {
		fmt.Println("cannot encode:", err)
		return
	}
	fmt.Println(string(out))

	var back Account
	err = json.Unmarshal([]byte(`{"id":"42","name":"Bo","Password":"x","country":"BR"}`), &back)
	fmt.Printf("%+v err: %v\n", back, err)
}
