package main

import (
	"fmt"
	"log"
	"os"

	"github.com/Eyevinn/mp4ff/mp4"
)

func main() {
	file, err := os.Open("data/prog_8s.mp4")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	f, err := mp4.DecodeFile(file, mp4.WithDecodeMode(mp4.DecModeLazyMdat))
	if err != nil {
		log.Fatal(err)
	}
	var audio *mp4.TrakBox
	for _, trak := range f.Moov.Traks {
		if trak.Mdia.Hdlr.HandlerType == "soun" {
			audio = trak
		}
	}
	fmt.Println("mdat is lazy:", f.Mdat.IsLazy())

	_, err = f.ReadSampleData(audio, 1, 1, nil, nil)
	fmt.Println("without the file:", err)

	data, err := f.ReadSampleData(audio, 1, 1, file, nil)
	fmt.Println("with the file:", len(data), "bytes", err)
}
