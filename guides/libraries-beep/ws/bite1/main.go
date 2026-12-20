package main

import (
	"bytes"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/wav"

	"example.com/beepdemo/tone"
)

func main() {
	data := tone.Wav()
	// Pretend the download stopped halfway: the header, then half the audio.
	half := data[:tone.HeaderSize+(len(data)-tone.HeaderSize)/2]

	s, _, err := wav.Decode(bytes.NewReader(half))
	if err != nil {
		panic(err)
	}
	fmt.Printf("header says %d samples, the file has %d\n\n", s.Len(), (len(half)-tone.HeaderSize)/4)

	buf := make([][2]float64, 4096)
	for call := 1; call <= 5; call++ {
		n, ok := s.Stream(buf)
		fmt.Printf("call %d: n=%d ok=%v err=%v\n", call, n, ok, s.Err())
	}

	// Now the same file as the first track of a playlist, with a second track behind it.
	s.Seek(0)
	var secondStarted atomic.Bool
	second := beep.StreamerFunc(func(samples [][2]float64) (int, bool) {
		secondStarted.Store(true)
		return 0, false
	})
	playlist := beep.Seq(s, second)

	var calls atomic.Int32
	go func() {
		for {
			_, ok := playlist.Stream(buf)
			calls.Add(1)
			if !ok {
				return
			}
		}
	}()
	time.Sleep(2 * time.Second)
	fmt.Printf("\nafter 2 seconds: %d calls to playlist.Stream have returned, second track started: %v\n",
		calls.Load(), secondStarted.Load())
}
