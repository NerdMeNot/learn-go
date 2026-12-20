package main

import (
	"fmt"
	"time"

	"example.com/pion/pair"
)

func main() {
	offerer, answerer := pair.New()
	defer offerer.Close()
	defer answerer.Close()

	// The answering side never calls OnDataChannel.
	dc, err := offerer.CreateDataChannel("chat", nil)
	if err != nil {
		panic(err)
	}
	open := make(chan struct{})
	dc.OnOpen(func() { close(open) })
	pair.Connect(offerer, answerer)
	<-open
	fmt.Println("OnOpen ran, state:", dc.ReadyState())

	time.Sleep(time.Second)
	fmt.Println("a second later:", dc.ReadyState())
	fmt.Println("SendText:", dc.SendText("hello"))
}
