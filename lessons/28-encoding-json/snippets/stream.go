package main

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type Task struct {
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

func main() {
	input := `{"title": "buy milk", "done": true}
{"title": "call Ana"}
{"title": "fix bike"}
`
	dec := json.NewDecoder(strings.NewReader(input))
	for {
		var t Task
		err := dec.Decode(&t)
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println(t.Title, t.Done)
	}
}
