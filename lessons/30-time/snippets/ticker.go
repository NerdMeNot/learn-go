package main

import (
	"fmt"
	"time"
)

func main() {
	tk := time.NewTicker(20 * time.Millisecond)
	defer tk.Stop() // a ticker runs until stopped

	start := time.Now()
	for i := 1; i <= 3; i++ {
		<-tk.C
		fmt.Println("tick", i)
	}
	fmt.Println("at least 60ms:", time.Since(start) >= 60*time.Millisecond)
}
