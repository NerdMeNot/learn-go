package main

import (
	"fmt"
	"runtime"
	"time"

	"example.com/pion/pair"
)

func main() {
	fmt.Println("goroutines before:", runtime.NumGoroutine())

	offerer, answerer := pair.New()
	if _, err := offerer.CreateDataChannel("chat", nil); err != nil {
		panic(err)
	}
	pair.Connect(offerer, answerer)
	time.Sleep(time.Second)
	fmt.Println("goroutines with one connected pair:", runtime.NumGoroutine())

	offerer.Close()
	answerer.Close()
	time.Sleep(time.Second)
	fmt.Println("goroutines after Close on both:", runtime.NumGoroutine())
}
