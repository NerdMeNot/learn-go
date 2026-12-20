// Package tone makes a half second of 440 Hz as the bytes of a stereo WAV file, so
// the other programs have audio to work on without shipping any.
package tone

import (
	"os"
	"time"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/generators"
	"github.com/gopxl/beep/v2/wav"
)

const (
	// Samples is how many samples the clip has.
	Samples = 22050
	// HeaderSize is the size of the header wav.Encode writes.
	HeaderSize = 44
)

// Wav returns the clip as a WAV file held in memory.
func Wav() []byte {
	sr := beep.SampleRate(44100)
	sine, err := generators.SineTone(sr, 440)
	if err != nil {
		panic(err)
	}
	f, err := os.CreateTemp("", "tone-*.wav")
	if err != nil {
		panic(err)
	}
	defer os.Remove(f.Name())
	format := beep.Format{SampleRate: sr, NumChannels: 2, Precision: 2}
	if err := wav.Encode(f, beep.Take(sr.N(time.Second/2), sine), format); err != nil {
		panic(err)
	}
	data, err := os.ReadFile(f.Name())
	if err != nil {
		panic(err)
	}
	return data
}
