package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/Eyevinn/mp4ff/avc"
	"github.com/Eyevinn/mp4ff/mp4"
)

func main() {
	f, err := mp4.ReadMP4File("data/prog_8s.mp4")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("brands:", f.Ftyp.MajorBrand(), f.Ftyp.CompatibleBrands())
	fmt.Println("fragmented:", f.IsFragmented())

	for _, trak := range f.Moov.Traks {
		mdhd := trak.Mdia.Mdhd
		length := time.Duration(mdhd.Duration) * time.Second / time.Duration(mdhd.Timescale)
		fmt.Printf("track %d: %s, %s, %d samples, length %d in units of 1/%d s = %v\n",
			trak.Tkhd.TrackID,
			trak.Mdia.Hdlr.HandlerType,
			trak.Mdia.Minf.Stbl.Stsd.Children[0].Type(),
			trak.GetNrSamples(),
			mdhd.Duration,
			mdhd.Timescale,
			length)

		samples, err := trak.GetSampleData(1, 3)
		if err != nil {
			log.Fatal(err)
		}
		for i, s := range samples {
			fmt.Printf("  sample %d: duration %d, %d bytes\n", i+1, s.Dur, s.Size)
		}

		if trak.Mdia.Hdlr.HandlerType != "vide" {
			continue
		}
		data, err := f.ReadSampleData(trak, 1, 1, nil, nil)
		if err != nil {
			log.Fatal(err)
		}
		nalus, err := avc.GetNalusFromSample(data)
		if err != nil {
			log.Fatal(err)
		}
		for _, nalu := range nalus {
			fmt.Printf("  inside sample 1: %v, %d bytes\n", avc.GetNaluType(nalu[0]), len(nalu))
		}
	}

	// Write it back out and compare with what we read.
	if err := mp4.WriteToFile(f, "copy.mp4"); err != nil {
		log.Fatal(err)
	}
	before, _ := os.ReadFile("data/prog_8s.mp4")
	after, _ := os.ReadFile("copy.mp4")
	fmt.Println("copy is byte-for-byte the same:", bytes.Equal(before, after))
}
