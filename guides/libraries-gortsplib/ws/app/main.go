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
	// A fake camera, so this runs without one. See cam/cam.go.
	camera, err := cam.Start(false, 0)
	if err != nil {
		log.Fatal(err)
	}
	defer camera.Close()

	go func() {
		camera.WaitForPlay()
		for i := 0; i < 20; i++ {
			naluType, size := byte(1), 400 // an ordinary frame
			if i%5 == 0 {
				naluType, size = 5, 3000 // a keyframe, every fifth one
			}
			if _, err := camera.Send(naluType, size); err != nil {
				log.Fatal(err)
			}
			time.Sleep(40 * time.Millisecond)
		}
	}()

	// From here on it is what you would write for a real camera.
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
	if medi == nil {
		log.Fatal("no H264 stream")
	}
	fmt.Printf("the camera offers %d media: %s, %s\n", len(desc.Medias), medi.Type, h264.RTPMap())

	dec, err := h264.CreateDecoder()
	if err != nil {
		log.Fatal(err)
	}
	if _, err := c.Setup(desc.BaseURL, medi, 0, 0); err != nil {
		log.Fatal(err)
	}
	fmt.Println("transport:", c.Transport().Session.Protocol)

	frames := make(chan string, 32)
	packets := 0
	c.OnPacketRTP(medi, h264, func(pkt *rtp.Packet) {
		packets++
		pts, ok := c.PacketPTS(medi, pkt)
		if !ok {
			return // no timestamp yet
		}
		au, err := dec.Decode(pkt)
		if err == rtph264.ErrMorePacketsNeeded {
			return // this frame is in several packets, and not all of them are here yet
		}
		if err != nil {
			log.Fatal(err)
		}
		kind := "ordinary"
		if au[0][0] == 5 {
			kind = "keyframe"
		}
		frames <- fmt.Sprintf("%-8s %4d bytes, %d packets, PTS %d ticks (%v)",
			kind, len(au[0]), packets, pts, time.Duration(pts)*time.Second/90000)
		packets = 0
	})

	if _, err := c.Play(nil); err != nil {
		log.Fatal(err)
	}
	for i := 1; i <= 7; i++ {
		fmt.Printf("frame %d: %s\n", i, <-frames)
	}
}
