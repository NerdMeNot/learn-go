package main

import (
	"encoding/json"
	"fmt"
)

type Task struct {
	Title string
	Done  bool
}

func main() {
	t := Task{Title: "buy milk", Done: false}

	out, err := json.Marshal(t)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(out))
}
