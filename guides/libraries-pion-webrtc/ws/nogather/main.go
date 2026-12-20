package main

import (
	"fmt"
	"strings"
	"time"

	"example.com/pion/pair"
)

func main() {
	offerer, answerer := pair.New()
	defer offerer.Close()
	defer answerer.Close()

	if _, err := offerer.CreateDataChannel("chat", nil); err != nil {
		panic(err)
	}

	// The same signaling as before, minus the wait for gathering.
	offer, _ := offerer.CreateOffer(nil)
	offerer.SetLocalDescription(offer)
	sentOffer := *offerer.LocalDescription()
	answerer.SetRemoteDescription(sentOffer)
	answer, _ := answerer.CreateAnswer(nil)
	answerer.SetLocalDescription(answer)
	sentAnswer := *answerer.LocalDescription()
	offerer.SetRemoteDescription(sentAnswer)

	fmt.Println("candidates in the offer:", strings.Count(sentOffer.SDP, "a=candidate"))
	fmt.Println("candidates in the answer:", strings.Count(sentAnswer.SDP, "a=candidate"))
	time.Sleep(5 * time.Second)
	fmt.Println("offerer: ", offerer.ConnectionState(), "/ ICE", offerer.ICEConnectionState())
	fmt.Println("answerer:", answerer.ConnectionState(), "/ ICE", answerer.ICEConnectionState())
}
