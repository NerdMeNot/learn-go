package main

import (
	"bytes"
	"fmt"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/wav"

	"example.com/beepdemo/tone"
)

// count streams everything s has and returns how many samples that was.
func count(s beep.Streamer) int {
	buf := make([][2]float64, 4096)
	total := 0
	for {
		n, ok := s.Stream(buf)
		total += n
		if !ok {
			return total
		}
	}
}

func open() beep.StreamSeekCloser {
	s, _, err := wav.Decode(bytes.NewReader(tone.Wav()))
	if err != nil {
		panic(err)
	}
	return s
}

func main() {
	fmt.Println("one play of the clip:", count(open()))
	fmt.Println("Loop(3, s):", count(beep.Loop(3, open())))

	for _, times := range []int{3, 2} {
		l, err := beep.Loop2(open(), beep.LoopTimes(times))
		if err != nil {
			panic(err)
		}
		fmt.Printf("Loop2(s, LoopTimes(%d)): %d\n", times, count(l))
	}
}
