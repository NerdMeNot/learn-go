// look plays the recording of one question down a phone line and prints what arrives, packet by packet:
// what audio is, as numbers.
package main

import (
	"fmt"
	"strings"

	"gohelp/internal/audio"
	"gohelp/internal/line"
	"gohelp/internal/speech"
)

func main() {
	caller, agent := line.New()
	go func() {
		defer caller.Close()
		clip := speech.Clip("goroutine")
		for i := 0; i < len(clip); i += audio.FrameSize {
			frame := audio.Silence()
			copy(frame, clip[i:min(i+audio.FrameSize, len(clip))])
			caller.Write(frame) // one frame every 20ms in real life; here we only want to look
		}
	}()

	var frames [][]byte
	for f := range agent.In {
		frames = append(frames, f)
	}
	fmt.Printf("%q, played down the line, arrived as %d packets of %d bytes: %d bytes, %.2f seconds.\n",
		speech.Said["goroutine"], len(frames), audio.FrameSize, len(frames)*audio.FrameSize, float64(len(frames))*audio.FrameTime.Seconds())

	loudest := 0
	for i, f := range frames {
		if audio.Level(f) > audio.Level(frames[loudest]) {
			loudest = i
		}
	}
	fmt.Printf("\nThe loudest packet is number %d. Its first 40 numbers (of %d):\n", loudest, audio.FrameSize)
	var nums []string
	for _, b := range frames[loudest][:40] {
		nums = append(nums, fmt.Sprintf("%d", audio.Sample(b)))
	}
	fmt.Println(strings.Join(nums, " "))

	fmt.Println("\nHow loud each packet is (one line in four):")
	for i := 0; i < len(frames); i += 4 {
		lvl := audio.Level(frames[i])
		fmt.Printf("%3d %5d %s\n", i, lvl, strings.Repeat("#", lvl/200))
	}
}
