package turn

import (
	"slices"
	"testing"
	"time"

	"gohelp/internal/audio"
	"gohelp/internal/speech"
)

func quiet(d time.Duration) []byte { return slices.Repeat(audio.Silence(), int(d/audio.FrameTime)) }

func padded(name string) []byte {
	b := speech.Clip(name)
	for len(b)%audio.FrameSize != 0 {
		b = append(b, 0xff)
	}
	return b
}

// feed pushes audio through a detector and returns what it said, in order.
func feed(d *Detector, sound []byte) (kinds []Kind) {
	for f := range slices.Chunk(sound, audio.FrameSize) {
		if e := d.Push(f); e.Kind != Nothing {
			kinds = append(kinds, e.Kind)
		}
	}
	return kinds
}

// "Is a channel", a breath of 300ms, "safe to close", a pause of 900ms, "twice?": the call the page uses.
func call() []byte {
	return slices.Concat(quiet(time.Second), padded("safe"), quiet(300*time.Millisecond), padded("toclose"),
		quiet(900*time.Millisecond), padded("twice"), quiet(2*time.Second))
}

func TestPatienceIsHowManyQuestionsYouHear(t *testing.T) {
	for _, tc := range []struct {
		patience time.Duration
		ended    int
	}{{200 * time.Millisecond, 3}, {500 * time.Millisecond, 2}, {1200 * time.Millisecond, 1}} {
		got := feed(New(tc.patience, 0), call())
		n := 0
		for _, k := range got {
			if k == Ended {
				n++
			}
		}
		if n != tc.ended {
			t.Errorf("patience %v heard %d questions, want %d", tc.patience, n, tc.ended)
		}
	}
}

func cough() []byte {
	b := make([]byte, 10*audio.FrameSize) // 200ms of loud noise
	for i := range b {
		b[i] = byte(0x90 + i%0x20)
	}
	return b
}

func TestACoughIsNotATurn(t *testing.T) {
	sound := slices.Concat(quiet(time.Second), cough(), quiet(2*time.Second))
	if got := feed(New(500*time.Millisecond, 300*time.Millisecond), sound); len(got) != 0 {
		t.Errorf("a detector that wants 300ms of speech reacted to a cough: %v", got)
	}
	if got := feed(New(500*time.Millisecond, 0), sound); !slices.Equal(got, []Kind{Started, Ended}) {
		t.Errorf("a detector with no minimum should have taken the cough for a turn, got %v", got)
	}
}

func TestStartedComesAfterTheMinimum(t *testing.T) {
	d := New(500*time.Millisecond, 300*time.Millisecond)
	var at int
	for i, f := range slices.Collect(slices.Chunk(slices.Concat(quiet(time.Second), padded("goroutine")), audio.FrameSize)) {
		if d.Push(f).Kind == Started {
			at = i
			break
		}
	}
	// the clip starts at frame 50; 300ms of loud frames is at least 15 of them
	if at < 50+14 {
		t.Errorf("Started came at frame %d, too early", at)
	}
}
