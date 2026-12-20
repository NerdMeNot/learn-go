package main

import (
	"encoding/json"
	"fmt"
)

type Task struct {
	Title string `json:"title"`
}

func main() {
	var t Task
	err := json.Unmarshal([]byte(`{"title": "call Ana"}`), t) // t, not &t
	fmt.Printf("task: %+v\nerr: %v\n", t, err)
}
