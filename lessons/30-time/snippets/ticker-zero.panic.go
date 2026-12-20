package main

import (
	"fmt"
	"time"
)

func main() {
	var every time.Duration // read from a config file that left it out
	tk := time.NewTicker(every)
	defer tk.Stop()
	fmt.Println("not reached")
}
