package main

import (
	"fmt"
	"image/png"
	"log"
	"os"
	"time"

	"github.com/asticode/go-astiav"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: app <media file>")
	}

	// Open the file and read enough of it to know what streams it has.
	fc := astiav.AllocFormatContext()
	defer fc.Free()
	if err := fc.OpenInput(os.Args[1], nil, nil); err != nil {
		log.Fatal("open: ", err)
	}
	defer fc.CloseInput()
	if err := fc.FindStreamInfo(nil); err != nil {
		log.Fatal("stream info: ", err)
	}

	fmt.Printf("format %s, %s long\n", fc.InputFormat().Name(), time.Duration(fc.Duration())*time.Microsecond)
	if md := fc.Metadata(); md != nil {
		if e := md.Get("title", nil, 0); e != nil {
			fmt.Printf("title %q\n", e.Value())
		}
	}

	// One decoder per stream.
	decoders := map[int]*astiav.CodecContext{}
	for _, s := range fc.Streams() {
		p := s.CodecParameters()
		switch p.MediaType() {
		case astiav.MediaTypeVideo:
			fmt.Printf("stream %d: video %s %dx%d at %s fps\n", s.Index(), p.CodecID().Name(), p.Width(), p.Height(), s.AvgFrameRate())
		case astiav.MediaTypeAudio:
			fmt.Printf("stream %d: audio %s %d Hz, %d channel(s)\n", s.Index(), p.CodecID().Name(), p.SampleRate(), p.ChannelLayout().Channels())
		default:
			continue
		}
		codec := astiav.FindDecoder(p.CodecID())
		cc := astiav.AllocCodecContext(codec)
		defer cc.Free()
		if err := p.ToCodecContext(cc); err != nil {
			log.Fatal("codec context: ", err)
		}
		if err := cc.Open(codec, nil); err != nil {
			log.Fatal("open decoder: ", err)
		}
		decoders[s.Index()] = cc
	}

	// Read packets, decode them, count what comes out.
	pkt := astiav.AllocPacket()
	defer pkt.Free()
	frame := astiav.AllocFrame()
	defer frame.Free()
	videoFrames, audioSamples := 0, 0
	drain := func(cc *astiav.CodecContext) {
		for cc.ReceiveFrame(frame) == nil {
			if cc.MediaType() == astiav.MediaTypeVideo {
				videoFrames++
				if videoFrames == 25 {
					save(frame, "frame25.png")
				}
			} else {
				audioSamples += frame.NbSamples()
			}
			frame.Unref()
		}
	}
	for fc.ReadFrame(pkt) == nil {
		if cc, ok := decoders[pkt.StreamIndex()]; ok {
			if err := cc.SendPacket(pkt); err != nil {
				log.Fatal("send packet: ", err)
			}
			drain(cc)
		}
		pkt.Unref()
	}
	// End of file. Tell every decoder, and collect the frames it was still holding.
	for _, cc := range decoders {
		if err := cc.SendPacket(nil); err != nil {
			log.Fatal("flush: ", err)
		}
		drain(cc)
	}
	fmt.Printf("decoded %d video frames and %d audio samples\n", videoFrames, audioSamples)
}

// save turns a decoded video frame into an image.Image and writes it as a PNG.
func save(frame *astiav.Frame, name string) {
	img, err := frame.Data().GuessImageFormat()
	if err != nil {
		log.Fatal(err)
	}
	if err := frame.Data().ToImage(img); err != nil {
		log.Fatal(err)
	}
	f, err := os.Create(name)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("wrote %s (%v, pixel format %s)\n", name, img.Bounds(), frame.PixelFormat())
}
