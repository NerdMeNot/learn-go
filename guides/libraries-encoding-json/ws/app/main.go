// Save a to-do list as JSON, then read it back.
package main

import (
	"encoding/json"
	"fmt"
	"log"
)

// The text in backquotes is a tag: it names the key in the JSON.
type Task struct {
	Title string   `json:"title"`
	Done  bool     `json:"done"`
	Tags  []string `json:"tags,omitempty"`
}

func main() {
	tasks := []Task{
		{Title: "buy milk", Tags: []string{"home"}},
		{Title: "pay rent", Done: true},
	}

	// Marshal turns a Go value into JSON bytes.
	data, err := json.Marshal(tasks)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(data))

	// Unmarshal goes the other way. It needs a pointer to fill in.
	var back []Task
	if err := json.Unmarshal(data, &back); err != nil {
		log.Fatal(err)
	}
	for _, t := range back {
		fmt.Printf("%q done=%t tags=%v\n", t.Title, t.Done, t.Tags)
	}
}
