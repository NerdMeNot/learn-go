package main

import (
	"fmt"
	"time"
)

func main() {
	start := time.Now()
	defer func() { fmt.Println("took about", time.Since(start).Round(time.Second)) }()
	time.Sleep(1100 * time.Millisecond)
	fmt.Println("work done")
}
