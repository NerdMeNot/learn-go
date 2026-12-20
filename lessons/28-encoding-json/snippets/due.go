package main

import (
	"encoding/json"
	"fmt"
)

type Task struct {
	Title    string `json:"title"`
	DaysLeft int    `json:"days_left,omitempty"`
}

func main() {
	tasks := []Task{
		{Title: "pay rent", DaysLeft: 0}, // due today!
		{Title: "fix bike", DaysLeft: 7},
	}
	for _, t := range tasks {
		out, _ := json.Marshal(t)
		fmt.Println(string(out))
	}
}
