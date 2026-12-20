package main

import (
	"fmt"
	"time"
)

func main() {
	minutes := 25
	fmt.Println(time.Duration(minutes) * time.Minute)
}
