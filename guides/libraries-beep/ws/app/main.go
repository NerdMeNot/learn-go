package main

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/flac"
	"github.com/gopxl/beep/v2/mp3"
	"github.com/gopxl/beep/v2/vorbis"
	"github.com/gopxl/beep/v2/wav"
)

type file struct {
	name   string
	decode func(f *os.File) (beep.StreamSeekCloser, beep.Format, error)
}

func main() {
	files := []file{
		{"testdata/clip.wav", func(f *os.File) (beep.StreamSeekCloser, beep.Format, error) { return wav.Decode(f) }},
		{"testdata/clip.mp3", func(f *os.File) (beep.StreamSeekCloser, beep.Format, error) { return mp3.Decode(f) }},
		{"testdata/clip.flac", func(f *os.File) (beep.StreamSeekCloser, beep.Format, error) { return flac.Decode(f) }},
		{"testdata/clip.ogg", func(f *os.File) (beep.StreamSeekCloser, beep.Format, error) { return vorbis.Decode(f) }},
	}

	for _, c := range files {
		f, err := os.Open(c.name)
		if err != nil {
			panic(err)
		}
		s, format, err := c.decode(f)
		if err != nil {
			panic(err)
		}
		fmt.Printf("%-18s %d Hz, %d channels, %d samples, %v\n",
			c.name, format.SampleRate, format.NumChannels, s.Len(), format.SampleRate.D(s.Len()).Round(time.Millisecond))
		s.Close()
	}

	// A streamer is read like an io.Reader: give it a slice, it fills some of it.
	f, err := os.Open("testdata/clip.wav")
	if err != nil {
		panic(err)
	}
	s, format, err := wav.Decode(f)
	if err != nil {
		panic(err)
	}
	fmt.Println()
	buf := make([][2]float64, 10000)
	for {
		n, ok := s.Stream(buf)
		fmt.Printf("Stream returned n=%d ok=%v\n", n, ok)
		if !ok {
			break
		}
	}

	// Cut the first 100ms out of the WAV and save it as a new WAV.
	s.Seek(0)
	clip := beep.Take(format.SampleRate.N(100*time.Millisecond), s)
	out, err := os.CreateTemp("", "clip-*.wav")
	if err != nil {
		panic(err)
	}
	defer os.Remove(out.Name())
	if err := wav.Encode(out, clip, format); err != nil {
		panic(err)
	}
	out.Seek(0, io.SeekStart)
	saved, savedFormat, err := wav.Decode(out)
	if err != nil {
		panic(err)
	}
	fmt.Printf("\nsaved clip: %d samples, %v\n", saved.Len(), savedFormat.SampleRate.D(saved.Len()))
}
