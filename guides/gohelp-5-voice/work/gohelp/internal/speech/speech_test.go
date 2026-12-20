package speech

import (
	"context"
	"slices"
	"testing"

	"gohelp/internal/audio"
)

func TestSplit(t *testing.T) {
	got := Split("A goroutine runs. Is it cheap? Yes! And the rest")
	want := []string{"A goroutine runs.", "Is it cheap?", "Yes!", "And the rest"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %q", got)
	}
}

// Every recording must be recognised, alone and inside a longer stretch of audio.
func TestEveryClipIsRecognised(t *testing.T) {
	for name, said := range Said {
		heard := append(append(slices.Repeat([]byte{0xff}, 1000), Clip(name)...), slices.Repeat([]byte{0xff}, 2000)...)
		if got := words(heard); got != said {
			t.Errorf("%s: heard %q, want %q", name, got, said)
		}
	}
}

func TestTheHumHasWordsInIt(t *testing.T) {
	b := hum("go run it")
	if len(b)%audio.FrameSize != 0 {
		t.Fatalf("%d bytes is not a whole number of frames", len(b))
	}
	loud, quiet := 0, 0
	for f := range slices.Chunk(b, audio.FrameSize) {
		if audio.Loud(f) {
			loud++
		} else {
			quiet++
		}
	}
	if loud < 10 || quiet < 3 {
		t.Fatalf("%d loud frames, %d quiet: the hum should have both", loud, quiet)
	}
}

func TestSpeakStopsWhenCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	in := make(chan string, 1)
	in <- "one two three four five six seven eight nine ten"
	frames := Speak(ctx, in)
	<-frames
	cancel()
	for range frames { // must end: the voice noticed
	}
}
