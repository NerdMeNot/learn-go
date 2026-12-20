// patience asks one question, with two pauses in it, and lets three turn detectors with different amounts of
// patience listen to the same call. The call: "Is a channel", a short breath, "safe to close", a long pause
// as if checking something, then "twice?".
package main

import (
	"context"
	"fmt"
	"slices"
	"time"

	"gohelp/internal/audio"
	"gohelp/internal/speech"
	"gohelp/internal/turn"
)

func quiet(d time.Duration) []byte {
	return slices.Repeat(audio.Silence(), int(d/audio.FrameTime))
}

func padded(name string) []byte {
	b := speech.Clip(name)
	for len(b)%audio.FrameSize != 0 {
		b = append(b, 0xff)
	}
	return b
}

func main() {
	call := slices.Concat(
		quiet(time.Second),
		padded("safe"),
		quiet(300*time.Millisecond), // a breath
		padded("toclose"),
		quiet(900*time.Millisecond), // hang on, is that right?
		padded("twice"),
		quiet(2*time.Second),
	)

	patiences := []time.Duration{200 * time.Millisecond, 500 * time.Millisecond, 1200 * time.Millisecond}
	var detectors []*turn.Detector
	for _, p := range patiences {
		detectors = append(detectors, turn.New(p, 0))
	}
	turns := make([][][]byte, len(patiences))
	for frame := range slices.Chunk(call, audio.FrameSize) { // the detectors count frames, so there is no need to wait for them
		for i, d := range detectors {
			if e := d.Push(frame); e.Kind == turn.Ended {
				turns[i] = append(turns[i], e.Audio)
			}
		}
	}

	fmt.Println(`You said: "Is a channel  (breath)  safe to close  (hang on, is that right?)  twice?"`)
	for i, p := range patiences {
		s := "s"
		if len(turns[i]) == 1 {
			s = ""
		}
		fmt.Printf("\nAn agent that waits for %.1fs of quiet hears %d question%s:\n", p.Seconds(), len(turns[i]), s)
		for n, heard := range turns[i] {
			fmt.Printf("  %d. %s\n", n+1, speech.Finish(context.Background(), heard))
		}
	}
}
