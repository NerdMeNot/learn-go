package main

import (
	"fmt"
	"time"

	"github.com/pion/rtp"
	"github.com/pion/webrtc/v4"

	"example.com/pion/pair"
)

func main() {
	offerer, answerer := pair.New()
	defer offerer.Close()
	defer answerer.Close()

	// A track that sends RTP packets exactly as you hand them over.
	track, err := webrtc.NewTrackLocalStaticRTP(
		webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeOpus}, "audio", "microphone")
	if err != nil {
		panic(err)
	}
	sender, err := offerer.AddTrack(track)
	if err != nil {
		panic(err)
	}
	// Pion's examples read incoming RTCP like this: interceptors (NACK, for one)
	// process it when it is read.
	go func() {
		buf := make([]byte, 1500)
		for {
			if _, _, err := sender.Read(buf); err != nil {
				return
			}
		}
	}()

	done := make(chan struct{})
	answerer.OnTrack(func(remote *webrtc.TrackRemote, _ *webrtc.RTPReceiver) {
		fmt.Printf("track arrived: kind=%s codec=%s payload type=%d\n",
			remote.Kind(), remote.Codec().MimeType, remote.PayloadType())
		for range 3 {
			pkt, _, err := remote.ReadRTP()
			if err != nil {
				return
			}
			fmt.Printf("  seq=%d timestamp=%d payload=%q\n", pkt.SequenceNumber, pkt.Timestamp, pkt.Payload)
		}
		close(done)
	})

	pair.Connect(offerer, answerer)

	// Pion does not capture or encode anything. These are not real Opus
	// frames, just bytes: the other side gets them back unchanged.
	go func() {
		for i := uint16(0); ; i++ {
			err := track.WriteRTP(&rtp.Packet{
				Header: rtp.Header{
					Version:        2,
					SequenceNumber: 1000 + i,
					Timestamp:      uint32(960 * (i + 1)),
				},
				Payload: []byte(fmt.Sprintf("frame-%d", i)),
			})
			if err != nil {
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
	}()

	select {
	case <-done:
	case <-time.After(10 * time.Second):
		fmt.Println("timed out")
	}
}
