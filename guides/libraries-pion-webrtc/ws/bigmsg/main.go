package main

import (
	"fmt"
	"time"

	"github.com/pion/webrtc/v4"

	"example.com/pion/pair"
)

// send makes a fresh connected pair and sends one message of n bytes.
func send(api *webrtc.API, n int) {
	offerer, answerer := pair.NewWithAPI(api)
	defer offerer.Close()
	defer answerer.Close()

	got := make(chan int, 1)
	answerer.OnDataChannel(func(dc *webrtc.DataChannel) {
		dc.OnMessage(func(msg webrtc.DataChannelMessage) { got <- len(msg.Data) })
	})
	dc, err := offerer.CreateDataChannel("big", nil)
	if err != nil {
		panic(err)
	}
	open := make(chan struct{})
	dc.OnOpen(func() { close(open) })
	pair.Connect(offerer, answerer)
	<-open

	err = dc.Send(make([]byte, n))
	select {
	case m := <-got:
		fmt.Printf("  %8d bytes: Send returned %v, the other side received %d\n", n, err, m)
	case <-time.After(3 * time.Second):
		fmt.Printf("  %8d bytes: Send returned %v, the other side received nothing\n", n, err)
	}
}

func main() {
	fmt.Println("default settings:")
	for _, n := range []int{512 << 10, 1 << 20, 2 << 20, 8 << 20} {
		send(webrtc.NewAPI(), n)
	}

	fmt.Println("with SetSCTPMaxReceiveBufferSize(16 MiB):")
	var settings webrtc.SettingEngine
	settings.SetSCTPMaxReceiveBufferSize(16 << 20)
	send(webrtc.NewAPI(webrtc.WithSettingEngine(settings)), 8<<20)
}
