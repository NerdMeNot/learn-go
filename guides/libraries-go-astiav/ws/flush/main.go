package main

import (
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/asticode/go-astiav"
)

func main() {
	fmt.Println("frames in the file:", framesInFile(os.Args[1]))
	fmt.Println("decoded, stopping at the end of the file:", decode(os.Args[1], false))
	fmt.Println("decoded, flushing the decoder first:", decode(os.Args[1], true))
}

func framesInFile(path string) int64 {
	fc := astiav.AllocFormatContext()
	defer fc.Free()
	if err := fc.OpenInput(path, nil, nil); err != nil {
		log.Fatal(err)
	}
	defer fc.CloseInput()
	if err := fc.FindStreamInfo(nil); err != nil {
		log.Fatal(err)
	}
	for _, s := range fc.Streams() {
		if s.CodecParameters().MediaType() == astiav.MediaTypeVideo {
			return s.NbFrames()
		}
	}
	return 0
}

func decode(path string, flush bool) int {
	fc := astiav.AllocFormatContext()
	defer fc.Free()
	if err := fc.OpenInput(path, nil, nil); err != nil {
		log.Fatal(err)
	}
	defer fc.CloseInput()
	if err := fc.FindStreamInfo(nil); err != nil {
		log.Fatal(err)
	}
	stream, codec, err := fc.FindBestStream(astiav.MediaTypeVideo, -1, -1)
	if err != nil {
		log.Fatal(err)
	}
	cc := astiav.AllocCodecContext(codec)
	defer cc.Free()
	if err := stream.CodecParameters().ToCodecContext(cc); err != nil {
		log.Fatal(err)
	}
	if err := cc.Open(codec, nil); err != nil {
		log.Fatal(err)
	}

	pkt := astiav.AllocPacket()
	defer pkt.Free()
	frame := astiav.AllocFrame()
	defer frame.Free()

	count := 0
	receive := func() {
		for {
			if err := cc.ReceiveFrame(frame); err != nil {
				if !errors.Is(err, astiav.ErrEagain) && !errors.Is(err, astiav.ErrEof) {
					log.Fatal(err)
				}
				return
			}
			count++
			frame.Unref()
		}
	}
	for fc.ReadFrame(pkt) == nil {
		if pkt.StreamIndex() == stream.Index() {
			if err := cc.SendPacket(pkt); err != nil {
				log.Fatal(err)
			}
			receive()
		}
		pkt.Unref()
	}
	if flush {
		// A nil packet tells the decoder there is no more input, so it hands back
		// the frames it was still holding on to.
		if err := cc.SendPacket(nil); err != nil {
			log.Fatal(err)
		}
		receive()
	}
	return count
}
