// Package pair makes two PeerConnections in one process and connects them,
// so the programs on the page can skip the signaling and show one thing each.
package pair

import (
	"fmt"
	"time"

	"github.com/pion/webrtc/v4"
)

// New returns two PeerConnections that have not met yet.
func New() (offerer, answerer *webrtc.PeerConnection) {
	return NewWithAPI(webrtc.NewAPI())
}

// NewWithAPI is New for an API built with your own settings.
func NewWithAPI(api *webrtc.API) (offerer, answerer *webrtc.PeerConnection) {
	offerer, err := api.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		panic(err)
	}
	answerer, err = api.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		panic(err)
	}
	return offerer, answerer
}

// Connect swaps complete descriptions (ICE candidates included) and waits
// until both sides say "connected".
func Connect(offerer, answerer *webrtc.PeerConnection) {
	connected := make(chan struct{}, 2)
	for _, pc := range []*webrtc.PeerConnection{offerer, answerer} {
		pc.OnConnectionStateChange(func(s webrtc.PeerConnectionState) {
			if s == webrtc.PeerConnectionStateConnected {
				connected <- struct{}{}
			}
		})
	}

	offer, err := offerer.CreateOffer(nil)
	check(err)
	gathered := webrtc.GatheringCompletePromise(offerer)
	check(offerer.SetLocalDescription(offer))
	<-gathered
	check(answerer.SetRemoteDescription(*offerer.LocalDescription()))

	answer, err := answerer.CreateAnswer(nil)
	check(err)
	gathered = webrtc.GatheringCompletePromise(answerer)
	check(answerer.SetLocalDescription(answer))
	<-gathered
	check(offerer.SetRemoteDescription(*answerer.LocalDescription()))

	for range 2 {
		select {
		case <-connected:
		case <-time.After(15 * time.Second):
			panic(fmt.Sprintf("not connected: %s / %s", offerer.ConnectionState(), answerer.ConnectionState()))
		}
	}
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}
