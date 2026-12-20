package main

import (
	"fmt"

	"github.com/cloudwego/hertz/pkg/common/json"
)

func main() {
	// The same JSON package Hertz uses to read and write bodies.
	out, err := json.Marshal(map[string]bool{"ok": true})
	fmt.Println(string(out), err)
}
