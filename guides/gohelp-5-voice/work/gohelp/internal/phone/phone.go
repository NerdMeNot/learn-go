// Package phone is gohelp answering a phone call: the part that lives between the audio line and the voice
// seam. Each file here is one version of the loop that does it, from the obvious one to the one gohelp ships,
// so that a page can run them one after another. Agents lists them.
//
// All of them are built on the same three things: a line that carries 20ms frames (package line), a turn
// detector that guesses when the caller starts and stops talking (package turn), and gohelp itself (an
// agent.Session, and the voice.Responder that step 5 put on top of it).
package phone

import (
	"context"
	"time"

	"gohelp/internal/agent"
	"gohelp/internal/audio"
	"gohelp/internal/line"
	"gohelp/internal/speech"
	"gohelp/internal/turn"
	"gohelp/internal/voice"
)

// Deps is what every version of the agent is given.
type Deps struct {
	Line    *line.End          // the agent's end of the phone line
	Session *agent.Session     // gohelp
	Resp    *voice.Responder   // the step 5 seam, built on Session
	Mark    func(stage string) // tells the test rig that a stage has just finished; it writes the time down
}

// Agent answers a call until ctx ends or the line is closed.
type Agent func(ctx context.Context, d Deps)

// Agents are the versions, in the order the page builds them.
var Agents = map[string]Agent{
	"naive":  Naive,
	"stream": Stream,
	"paced":  Paced,
	"cancel": Cancel,
	"barge":  Barge,
	"final":  Final,
}

func (d Deps) mark(stage string) {
	if d.Mark != nil {
		d.Mark(stage)
	}
}

// listen runs the turn detector over what arrives on the line and passes on each finished turn.
func listen(d Deps, patience, minSpeech time.Duration) <-chan []byte {
	turns := make(chan []byte, 10)
	go func() {
		defer close(turns)
		det := turn.New(patience, minSpeech)
		for frame := range d.Line.In {
			if e := det.Push(frame); e.Kind == turn.Ended {
				turns <- e.Audio
			}
		}
	}()
	return turns
}

// say asks gohelp the question through the voice seam, and returns the audio of the answer as it is made:
// the model writes, each finished sentence goes to the voice, and the voice makes frames.
func (d Deps) say(ctx context.Context, question string) <-chan []byte {
	sentences := make(chan string, 100)
	var parts speech.Sentences
	first := true
	_, err := d.Resp.Ask(ctx, question, voice.Handler{
		OnDelta: func(piece string) {
			if s, ok := parts.Push(piece); ok {
				if first {
					d.mark("llm")
					first = false
				}
				sentences <- s
			}
		},
		OnDone: func(string, error) {
			if s, ok := parts.Flush(); ok {
				sentences <- s
			}
			close(sentences)
		},
	})
	if err != nil { // the seam is closed: there will be no answer
		close(sentences)
	}
	return d.tap("tts", speech.Speak(ctx, sentences))
}

// tap passes frames on, and tells the rig when the first one went by.
func (d Deps) tap(stage string, in <-chan []byte) <-chan []byte {
	out := make(chan []byte, cap(in))
	go func() {
		defer close(out)
		first := true
		for f := range in {
			if first {
				d.mark(stage)
				first = false
			}
			out <- f
		}
	}()
	return out
}

// ticker is the clock a microphone has: one frame every 20ms.
func ticker() *time.Ticker { return time.NewTicker(audio.FrameTime) }
