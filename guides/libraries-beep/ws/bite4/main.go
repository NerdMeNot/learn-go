package main

import (
	"fmt"
	"time"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/generators"
	"github.com/gopxl/beep/v2/speaker"
)

func main() {
	sr := beep.SampleRate(44100)
	if err := speaker.Init(sr, sr.N(time.Second/10)); err != nil {
		fmt.Println("no sound:", err)
		return
	}
	sine, err := generators.SineTone(sr, 440)
	if err != nil {
		panic(err)
	}
	speaker.PlayAndWait(beep.Take(sr.N(time.Second), sine))
}
