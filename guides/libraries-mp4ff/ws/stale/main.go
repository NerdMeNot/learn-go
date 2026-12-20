package main

import (
	"fmt"
	"log"

	"github.com/Eyevinn/mp4ff/mp4"
)

// show prints where the mdat payload starts, where the track says its first
// chunk is, and the first bytes that ReadSampleData finds there.
func show(label, path string) {
	f, err := mp4.ReadMP4File(path)
	if err != nil {
		log.Fatal(err)
	}
	video := videoTrack(f)
	fmt.Printf("%s:\n", label)
	fmt.Println("  mdat payload starts at byte", f.Mdat.PayloadAbsoluteOffset())
	fmt.Println("  video chunk 1 is at byte  ", video.Mdia.Minf.Stbl.Stco.ChunkOffset[0])
	data, err := f.ReadSampleData(video, 1, 1, nil, nil)
	if err != nil {
		fmt.Println("  first sample:", err)
		return
	}
	fmt.Printf("  first sample starts with % x\n", data[:8])
}

func videoTrack(f *mp4.File) *mp4.TrakBox {
	for _, trak := range f.Moov.Traks {
		if trak.Mdia.Hdlr.HandlerType == "vide" {
			return trak
		}
	}
	log.Fatal("no video track")
	return nil
}

func main() {
	show("original", "data/prog_8s.mp4")

	f, err := mp4.ReadMP4File("data/prog_8s.mp4")
	if err != nil {
		log.Fatal(err)
	}

	// Add 1000 bytes of padding to the moov box and write the file out.
	padding := mp4.NewFreeBox(make([]byte, 1000))
	f.Moov.AddChild(padding)
	if err := mp4.WriteToFile(f, "edited.mp4"); err != nil {
		log.Fatal(err)
	}
	show("after adding a box to moov", "edited.mp4")

	// Everything after the moov moved by the size of the new box.
	// Tell every track.
	shift := uint32(padding.Size())
	for _, trak := range f.Moov.Traks {
		stco := trak.Mdia.Minf.Stbl.Stco
		for i := range stco.ChunkOffset {
			stco.ChunkOffset[i] += shift
		}
	}
	if err := mp4.WriteToFile(f, "fixed.mp4"); err != nil {
		log.Fatal(err)
	}
	show("after moving every chunk offset", "fixed.mp4")
}
