package main

import (
	"fmt"
	"log"

	"github.com/Eyevinn/mp4ff/mp4"
)

func main() {
	f, err := mp4.ReadMP4File("data/prog_8s.mp4")
	if err != nil {
		log.Fatal(err)
	}
	trak := f.Moov.Traks[0]
	_, err = trak.GetSampleData(0, 2)
	fmt.Println("samples 0 to 2:", err)
	samples, err := trak.GetSampleData(1, 3)
	fmt.Println("samples 1 to 3:", len(samples), err)
}
