package main

import (
	"encoding/json"
	"fmt"
)

type Task struct {
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

func main() {
	// The sender wrote "finished" where we expect "done".
	body := []byte(`{"title": "fix bike", "finished": true}`)

	var t Task
	err := json.Unmarshal(body, &t)
	fmt.Printf("%+v err: %v\n", t, err)
}
