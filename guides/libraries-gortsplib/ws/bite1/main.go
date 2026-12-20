package main

import (
	"fmt"
	"log"
	"time"

	"github.com/pion/rtp"

	"github.com/bluenviron/gortsplib/v5"
	"github.com/bluenviron/gortsplib/v5/pkg/base"
	"github.com/bluenviron/gortsplib/v5/pkg/format"
	"github.com/bluenviron/gortsplib/v5/pkg/format/rtph264"

	"example.com/rtsp/cam"
)

func main() {
	camera, err := cam.Start(false, 0)
	if err != nil {
		log.Fatal(err)
	}
	defer camera.Close()

	// You connect to a camera that has been running for a while:
	// three ordinary frames arrive before the next keyframe.
	go func() {
		camera.WaitForPlay()
		for _, naluType := range []byte{1, 1, 1, 5, 1, 1, 1} {
			if _, err := camera.Send(naluType, 400); err != nil {
				log.Fatal(err)
			}
			time.Sleep(40 * time.Millisecond)
		}
	}()

	u, err := base.ParseURL("rtsp://127.0.0.1:8554/stream")
	if err != nil {
		log.Fatal(err)
	}
	c := gortsplib.Client{Scheme: u.Scheme, Host: u.Host}
	if err := c.Start(); err != nil {
		log.Fatal(err)
	}
	defer c.Close()
	desc, _, err := c.Describe(u)
	if err != nil {
		log.Fatal(err)
	}
	var h264 *format.H264
	medi := desc.FindFormat(&h264)
	dec, err := h264.CreateDecoder()
	if err != nil {
		log.Fatal(err)
	}
	if _, err := c.Setup(desc.BaseURL, medi, 0, 0); err != nil {
		log.Fatal(err)
	}

	done := make(chan struct{})
	n := 0
	c.OnPacketRTP(medi, h264, func(pkt *rtp.Packet) {
		pts, ok := c.PacketPTS(medi, pkt)
		au, err := dec.Decode(pkt)
		if err == rtph264.ErrMorePacketsNeeded {
			return
		}
		if err != nil {
			log.Fatal(err)
		}
		n++
		fmt.Printf("frame %d: NAL type %d, PacketPTS = %d, %v\n", n, au[0][0], pts, ok)
		if n == 7 {
			close(done)
		}
	})
	if _, err := c.Play(nil); err != nil {
		log.Fatal(err)
	}
	<-done
}
