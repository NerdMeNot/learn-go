package main

import (
	"encoding/json"
	"fmt"
)

type Task struct {
	Title    string `json:"title"`
	DaysLeft *int   `json:"days_left,omitempty"`
}

func main() {
	today := 0
	tasks := []Task{
		{Title: "pay rent", DaysLeft: &today}, // due today
		{Title: "call Ana"},                   // no due date
	}
	for _, t := range tasks {
		out, _ := json.Marshal(t)
		fmt.Println(string(out))
	}
}
