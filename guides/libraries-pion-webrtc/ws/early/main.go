package main

import (
	"fmt"
	"time"

	"github.com/pion/webrtc/v4"

	"example.com/pion/pair"
)

func main() {
	offerer, answerer := pair.New()
	defer offerer.Close()
	defer answerer.Close()

	// The answering side has a handler, so it keeps the channel.
	answerer.OnDataChannel(func(*webrtc.DataChannel) {})

	dc, err := offerer.CreateDataChannel("chat", nil)
	if err != nil {
		panic(err)
	}

	// Nothing has been negotiated yet, so the channel is not open.
	fmt.Println("state right after creating it:", dc.ReadyState())
	fmt.Println("SendText right after creating it:", dc.SendText("hello"))

	open := make(chan struct{})
	dc.OnOpen(func() { close(open) })
	pair.Connect(offerer, answerer)
	select {
	case <-open:
	case <-time.After(10 * time.Second):
		panic("never opened")
	}
	fmt.Println("state once OnOpen has run:", dc.ReadyState())
	fmt.Println("SendText once it is open:", dc.SendText("hello"))
}
