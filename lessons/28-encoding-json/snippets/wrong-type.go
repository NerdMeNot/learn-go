package main

import (
	"encoding/json"
	"fmt"
)

type Task struct {
	Done  bool   `json:"done"`
	Title string `json:"title"`
}

func main() {
	var t Task
	body := []byte(`{"done": "yes", "title": "call Ana"}`)

	err := json.Unmarshal(body, &t)
	fmt.Println("err:", err)
	fmt.Printf("t:   %+v\n", t)
}
