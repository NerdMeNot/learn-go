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

	// The answerer is handed the channel, but only starts listening half a
	// second later (pretend something else had to be set up first).
	channels := make(chan *webrtc.DataChannel, 1)
	answerer.OnDataChannel(func(dc *webrtc.DataChannel) { channels <- dc })

	dc, err := offerer.CreateDataChannel("chat", nil)
	if err != nil {
		panic(err)
	}
	dc.OnOpen(func() {
		dc.SendText("first")
		time.Sleep(time.Second)
		dc.SendText("second")
	})

	pair.Connect(offerer, answerer)
	remote := <-channels
	time.Sleep(500 * time.Millisecond)

	got := make(chan string, 2)
	remote.OnMessage(func(msg webrtc.DataChannelMessage) { got <- string(msg.Data) })

	select {
	case msg := <-got:
		fmt.Println("the first message the answerer saw:", msg)
	case <-time.After(5 * time.Second):
		fmt.Println("nothing arrived")
	}
}
