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
	trak := f.Moov.Traks[0]
	mdhd := trak.Mdia.Mdhd

	fmt.Println("samples:", trak.GetNrSamples())
	fmt.Println("length:", time.Duration(mdhd.Duration)*time.Second/time.Duration(mdhd.Timescale))
	fmt.Println("mdat is nil:", f.Mdat == nil)

	_, err = trak.GetSampleData(1, 3)
	fmt.Println("GetSampleData(1, 3):", err)
}
