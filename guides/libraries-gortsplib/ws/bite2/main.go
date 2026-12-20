package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/pion/rtp"

	"github.com/bluenviron/gortsplib/v5"
	"github.com/bluenviron/gortsplib/v5/pkg/base"
	"github.com/bluenviron/gortsplib/v5/pkg/format"

	"example.com/rtsp/cam"
)

func main() {
	// go run ./bite2 [queue size]
	queueSize := 0
	if len(os.Args) > 1 {
		queueSize, _ = strconv.Atoi(os.Args[1])
	}

	camera, err := cam.Start(true, queueSize)
	if err != nil {
		log.Fatal(err)
	}
	defer camera.Close()

	u, err := base.ParseURL("rtsp://127.0.0.1:8554/stream")
	if err != nil {
		log.Fatal(err)
	}
	tcp := gortsplib.ProtocolTCP
	var lost atomic.Uint64
	c := gortsplib.Client{
		Scheme:        u.Scheme,
		Host:          u.Host,
		Protocol:      &tcp,
		OnPacketsLost: func(n uint64) { lost.Add(n) },
	}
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
	if _, err := c.Setup(desc.BaseURL, medi, 0, 0); err != nil {
		log.Fatal(err)
	}
	var received atomic.Int64
	c.OnPacketRTP(medi, h264, func(*rtp.Packet) { received.Add(1) })
	if _, err := c.Play(nil); err != nil {
		log.Fatal(err)
	}
	camera.WaitForPlay()

	// One keyframe of a megabyte, handed over in one go.
	sent, err := camera.Send(5, 1_000_000)
	if err != nil {
		log.Fatal(err)
	}
	time.Sleep(time.Second)
	fmt.Printf("WritePacketRTP: %d packets, no error\n", sent)
	fmt.Printf("server could not queue: %d\n", camera.WriteErrors.Load())
	fmt.Printf("client received:        %d\n", received.Load())
	fmt.Printf("client says lost:       %d\n", lost.Load())
}
