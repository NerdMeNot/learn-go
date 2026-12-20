package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("constant:", 3*time.Second) // 3 is untyped, so it becomes a Duration

	seconds := 3 // an int variable
	fmt.Println("variable:", time.Duration(seconds)*time.Second)
}
