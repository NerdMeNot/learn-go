package main

import (
	"fmt"
	"time"
)

func main() {
	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop() // not needed for garbage collection since Go 1.23, but it stops the ticks at once

	stop := time.After(time.Second)
	for beat := 1; ; beat++ {
		select {
		case <-ticker.C:
			fmt.Println("heartbeat", beat)
			if beat == 3 {
				fmt.Println("enough")
				return
			}
		case <-stop:
			fmt.Println("stopped")
			return
		}
	}
}
