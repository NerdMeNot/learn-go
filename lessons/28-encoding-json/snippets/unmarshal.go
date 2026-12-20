package main

import (
	"encoding/json"
	"fmt"
)

type Task struct {
	Title    string `json:"title"`
	Done     bool   `json:"done"`
	Priority int    `json:"priority"`
}

func main() {
	body := []byte(`{"title": "call Ana", "done": true}`)

	t := Task{Priority: 2} // our default
	err := json.Unmarshal(body, &t)
	if err != nil {
		fmt.Println("bad JSON:", err)
		return
	}
	fmt.Printf("%+v\n", t)
}
