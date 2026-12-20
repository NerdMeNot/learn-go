package main

import (
	"fmt"
	"strings"
	"time"
)

func main() {
	now := time.Now()
	wall := now.Round(0) // the same instant, with the monotonic reading removed

	fmt.Println("now carries a monotonic reading:", strings.Contains(now.String(), " m=+"))
	fmt.Println("now == wall:", now == wall)
	fmt.Println("now.Equal(wall):", now.Equal(wall))

	start := time.Now()
	time.Sleep(20 * time.Millisecond)
	elapsed := time.Since(start) // uses the monotonic readings
	fmt.Println("at least 20ms:", elapsed >= 20*time.Millisecond)
}
