package main

import (
	"encoding/json"
	"fmt"
)

type Task struct {
	Title string `json: "title"` // a space after the colon
	Done  bool   `json:"done"`
}

func main() {
	out, err := json.Marshal(Task{Title: "buy milk"})
	fmt.Println(string(out), err)
}
