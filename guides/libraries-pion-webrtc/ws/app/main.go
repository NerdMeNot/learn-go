package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/pion/webrtc/v4"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	offerer, err := webrtc.NewPeerConnection(webrtc.Configuration{})
	check(err)
	defer offerer.Close()
	answerer, err := webrtc.NewPeerConnection(webrtc.Configuration{})
	check(err)
	defer answerer.Close()

	// The answering side hears about the channel when the offer arrives.
	answerer.OnDataChannel(func(dc *webrtc.DataChannel) {
		dc.OnMessage(func(msg webrtc.DataChannelMessage) {
			fmt.Printf("answerer got %q on channel %q\n", msg.Data, dc.Label())
			check(dc.SendText("pong"))
		})
	})

	// The offering side makes the channel, and speaks when it opens.
	reply := make(chan string)
	dc, err := offerer.CreateDataChannel("chat", nil)
	check(err)
	dc.OnOpen(func() { check(dc.SendText("ping")) })
	dc.OnMessage(func(msg webrtc.DataChannelMessage) { reply <- string(msg.Data) })

	// Signaling. Here it is two function calls in one process. In real life
	// these two descriptions (SDP) travel over a WebSocket, an HTTP POST or a
	// pasted text box. Gathering must finish first, or the SDP has no addresses.
	offer, err := offerer.CreateOffer(nil)
	check(err)
	gathered := webrtc.GatheringCompletePromise(offerer)
	check(offerer.SetLocalDescription(offer))
	<-gathered
	fmt.Println("offer has a section for:")
	for _, line := range strings.Split(offerer.LocalDescription().SDP, "\r\n") {
		if strings.HasPrefix(line, "m=") {
			fmt.Println("  ", line)
		}
	}

	check(answerer.SetRemoteDescription(*offerer.LocalDescription()))
	answer, err := answerer.CreateAnswer(nil)
	check(err)
	gathered = webrtc.GatheringCompletePromise(answerer)
	check(answerer.SetLocalDescription(answer))
	<-gathered
	check(offerer.SetRemoteDescription(*answerer.LocalDescription()))

	select {
	case msg := <-reply:
		fmt.Printf("offerer got %q\n", msg)
	case <-time.After(10 * time.Second):
		fmt.Println("timed out:", offerer.ConnectionState(), answerer.ConnectionState())
		return
	}
	fmt.Println("offerer is", offerer.ConnectionState(), "and answerer is", answerer.ConnectionState())
}
