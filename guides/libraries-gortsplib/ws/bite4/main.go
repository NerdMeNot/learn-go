package main

import (
	"fmt"
	"log"

	"github.com/pion/rtp"

	"example.com/rtsp/cam"
)

func main() {
	camera, err := cam.Start(false, 0)
	if err != nil {
		log.Fatal(err)
	}
	defer camera.Close()

	// The stream was set up for payload type 96. This packet says 97.
	pkt := &rtp.Packet{
		Header:  rtp.Header{Version: 2, PayloadType: 97},
		Payload: []byte{1, 2, 3},
	}
	err = camera.Stream.WritePacketRTP(camera.Media, pkt)
	fmt.Println("WritePacketRTP returned:", err)
}
