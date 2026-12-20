package main

import (
	"encoding/json"
	"errors"
	"fmt"
)

type Task struct {
	Priority int `json:"priority"`
}

func main() {
	var t Task
	err := json.Unmarshal([]byte(`{"priority": "high"}`), &t)

	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		fmt.Println("field:", typeErr.Field)
		fmt.Println("JSON value:", typeErr.Value, "Go type:", typeErr.Type)
	}

	err = json.Unmarshal([]byte(`{"priority": 1,}`), &t)
	var syntaxErr *json.SyntaxError
	if errors.As(err, &syntaxErr) {
		fmt.Println("syntax error at byte", syntaxErr.Offset, "-", err)
	}
}
