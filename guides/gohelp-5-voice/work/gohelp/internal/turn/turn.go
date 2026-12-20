// Package turn decides when somebody has started talking, and when they've finished.
package turn

import (
	"time"

	"gohelp/internal/audio"
)

type Kind int

const (
	Nothing Kind = iota
	Started      // they've opened their mouth
	Ended        // they've finished, and here's what they said
)

type Event struct {
	Kind  Kind
	Audio []byte
}

type Detector struct {
	patience  int // this many quiet frames in a row means they've finished
	minSpeech int // this many loud frames means they've really started

	heard   []byte
	loud    int
	quiet   int
	started bool
}

// New makes a detector that waits for `patience` of quiet before calling a turn
// over, and ignores any noise with less than `minSpeech` of loud audio in it.
func New(patience, minSpeech time.Duration) *Detector {
	return &Detector{patience: int(patience / audio.FrameTime), minSpeech: max(1, int(minSpeech/audio.FrameTime))}
}

// Push takes the next 20ms and says whether anything just happened.
func (d *Detector) Push(frame []byte) Event {
	if audio.Loud(frame) {
		d.loud++
		d.quiet = 0
	} else if d.loud > 0 {
		d.quiet++
	}
	if d.loud == 0 {
		return Event{} // still waiting for them to say anything
	}
	d.heard = append(d.heard, frame...)

	if !d.started && d.loud >= d.minSpeech {
		d.started = true
		return Event{Kind: Started}
	}
	if d.quiet >= d.patience {
		e := Event{}
		if d.started { // a noise that never became speech is not a turn
			e = Event{Kind: Ended, Audio: d.heard}
		}
		d.heard, d.loud, d.quiet, d.started = nil, 0, 0, false
		return e
	}
	return Event{}
}
