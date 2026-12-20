package main

import (
	"fmt"
	"log"
	"sync/atomic"
	"time"

	"github.com/pion/rtp"

	"github.com/bluenviron/gortsplib/v5"
	"github.com/bluenviron/gortsplib/v5/pkg/base"
	"github.com/bluenviron/gortsplib/v5/pkg/description"
	"github.com/bluenviron/gortsplib/v5/pkg/format"

	"example.com/rtsp/cam"
)

// play connects, registers the callback either before or after Setup,
// plays for a moment and returns how many packets the callback saw.
func play(callbackFirst bool) int {
	camera, err := cam.Start(false, 0)
	if err != nil {
		log.Fatal(err)
	}
	defer camera.Close()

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

	var count atomic.Int64
	callback := func(medi *description.Media, forma format.Format, pkt *rtp.Packet) { count.Add(1) }
	if callbackFirst {
		c.OnPacketRTPAny(callback)
	}
	if err := c.SetupAll(desc.BaseURL, desc.Medias); err != nil {
		log.Fatal(err)
	}
	if !callbackFirst {
		c.OnPacketRTPAny(callback)
	}
	if _, err := c.Play(nil); err != nil {
		log.Fatal(err)
	}
	camera.WaitForPlay()
	for i := 0; i < 10; i++ {
		if _, err := camera.Send(1, 400); err != nil {
			log.Fatal(err)
		}
		time.Sleep(20 * time.Millisecond)
	}
	return int(count.Load())
}

func main() {
	fmt.Println("OnPacketRTPAny before SetupAll:", play(true), "packets")
	fmt.Println("OnPacketRTPAny after SetupAll: ", play(false), "packets")
}
