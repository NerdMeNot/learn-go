package main

import (
	"fmt"
	"testing/synctest"
	"time"
)

func main() {
	// synctest.Run was the Go 1.24 experiment's API (GOEXPERIMENT=synctest).
	synctest.Run(func() {
		time.Sleep(time.Hour)
		fmt.Println("an hour of fake time passed")
	})
}
