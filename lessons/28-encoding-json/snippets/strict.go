package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

type Task struct {
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

func main() {
	body := `{"title": "fix bike", "finished": true}`

	dec := json.NewDecoder(strings.NewReader(body))
	dec.DisallowUnknownFields()

	var t Task
	err := dec.Decode(&t)
	fmt.Println("err:", err)
}
