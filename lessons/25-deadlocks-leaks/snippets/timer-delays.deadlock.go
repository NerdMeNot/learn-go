package main

import (
	"fmt"
	"time"
)

func main() {
	time.AfterFunc(time.Second, func() {
		fmt.Println("the timer fired")
	})
	ch := make(chan int)
	fmt.Println("waiting for a value nobody sends")
	<-ch // no deadlock report while the timer is pending
}
