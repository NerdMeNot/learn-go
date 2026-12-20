package main

import (
	"fmt"
	"time"
)

func main() {
	seconds := 3
	timeout := seconds * time.Second
	fmt.Println(timeout)
}
