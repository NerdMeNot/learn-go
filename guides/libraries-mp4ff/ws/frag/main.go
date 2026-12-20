package main

import (
	"fmt"
	"log"
	"time"

	"github.com/Eyevinn/mp4ff/mp4"
)

func main() {
	f, err := mp4.ReadMP4File("data/bbb5s_aac_sidx.mp4")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("fragmented:", f.IsFragmented())

	trak := f.Init.Moov.Trak
	timescale := trak.Mdia.Mdhd.Timescale
	trex := f.Init.Moov.Mvex.Trex
	fmt.Printf("%s track, timescale %d, %d segments\n",
		trak.Mdia.Hdlr.HandlerType, timescale, len(f.Segments))

	for i, seg := range f.Segments {
		for _, frag := range seg.Fragments {
			samples, err := frag.GetFullSamples(trex)
			if err != nil {
				log.Fatal(err)
			}
			start := time.Duration(samples[0].DecodeTime) * time.Second / time.Duration(timescale)
			fmt.Printf("segment %d: %d samples, starts at %v, first sample is %d bytes\n",
				i+1, len(samples), start, len(samples[0].Data))
		}
	}
}
