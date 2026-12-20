package main

import (
	"encoding/json"
	"fmt"
)

type Task struct {
	Title string `json:"title"`
	Done  bool   `json:"done"`
	Note  string `json:"-"` // stays in the program
}

func main() {
	t := Task{Title: "buy milk", Note: "the oat one"}

	out, err := json.Marshal(t)
	fmt.Println(string(out), err)
}
