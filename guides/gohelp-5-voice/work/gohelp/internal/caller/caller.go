// Package caller is the test rig: it is the person on the other end of the phone. It plays recordings into
// the line on a script, listens to what comes back, and says what the call was like for the caller.
//
// The important thing about it is where it measures. Every time in its report is when something reached
// the caller (the first loud frame of an answer arriving on the line), not when the agent thought it
// started. The agent's own marks ("I have decided you finished", "speech-to-text done") are used only to
// split the silence into pieces.
package caller

import (
	"fmt"
	"io"
	mrand "math/rand/v2"
	"slices"
	"strings"
	"sync"
	"time"

	"gohelp/internal/audio"
	"gohelp/internal/line"
	"gohelp/internal/speech"
)

// Scripts are the calls the rig knows how to make.
var Scripts = []string{"ask", "interrupt", "cough"}

type span struct {
	from, to time.Time
	what     string
}

type frameIn struct {
	at   time.Time
	loud bool
}

// Caller is one call in progress.
type Caller struct {
	mu    sync.Mutex
	queue []byte    // what is left of the thing being said
	heard []frameIn // every frame the agent has sent
	marks map[string][]time.Time
	said  []span
}

// Mark is what the agent calls to say a stage has just finished.
func (c *Caller) Mark(stage string) {
	c.mu.Lock()
	c.marks[stage] = append(c.marks[stage], time.Now())
	c.mu.Unlock()
}

// Call makes one call on the caller's end of the line, then hangs up, and writes what it heard to w.
func Call(script string, c *Caller, w io.Writer) error {
	question := c.say(speech.Clip("goroutine"), `"`+speech.Said["goroutine"]+`"`)
	var cut span
	switch script {
	case "ask":
		// Wait up to five seconds for an answer to start. If none does, say "hello?".
		for time.Since(question.to) < 5*time.Second && c.firstLoudAfter(question.to).IsZero() {
			time.Sleep(20 * time.Millisecond)
		}
		if c.firstLoudAfter(question.to).IsZero() {
			c.say(speech.Clip("hello"), `"`+speech.Said["hello"]+`"`)
		}
	case "interrupt", "cough":
		// Listen to three seconds of the answer, then talk over it.
		var began time.Time
		for began.IsZero() {
			if time.Since(question.to) > 20*time.Second {
				return fmt.Errorf("the agent never answered")
			}
			time.Sleep(20 * time.Millisecond)
			began = c.firstLoudAfter(question.to)
		}
		time.Sleep(time.Until(began.Add(3 * time.Second)))
		if script == "cough" {
			cut = c.say(cough(), "(coughs)")
		} else {
			cut = c.say(speech.Clip("channel"), `"`+speech.Said["channel"]+`"`)
		}
	default:
		return fmt.Errorf("no script %q (have: %s)", script, strings.Join(Scripts, ", "))
	}

	// Stay on the line until the agent has been quiet for six seconds.
	for {
		time.Sleep(100 * time.Millisecond)
		c.mu.Lock()
		end := c.said[len(c.said)-1].to
		c.mu.Unlock()
		if last := c.lastLoud(); last.After(end) {
			end = last
		}
		if time.Since(end) > 6*time.Second || time.Since(question.from) > 50*time.Second {
			break
		}
	}
	c.report(w, script, question, cut)
	return nil
}

// Start puts the caller on the line: a microphone that sends a frame every 20ms for the whole call, and an
// ear that writes down every frame that comes back and when.
func Start(l *line.End) *Caller {
	c := &Caller{marks: map[string][]time.Time{}}
	go func() {
		tick := time.NewTicker(audio.FrameTime)
		defer tick.Stop()
		for range tick.C {
			frame := audio.Silence()
			c.mu.Lock()
			n := copy(frame, c.queue)
			c.queue = c.queue[n:]
			c.mu.Unlock()
			l.Write(frame)
		}
	}()
	go func() {
		for f := range l.In {
			c.mu.Lock()
			c.heard = append(c.heard, frameIn{time.Now(), audio.Loud(f)})
			c.mu.Unlock()
		}
	}()
	time.Sleep(500 * time.Millisecond) // a moment of silence before anybody speaks
	return c
}

// say puts some audio in front of the microphone and waits until it has been sent.
func (c *Caller) say(sound []byte, what string) span {
	s := span{from: time.Now(), what: what}
	c.mu.Lock()
	c.queue = slices.Clone(sound)
	c.mu.Unlock()
	for {
		time.Sleep(5 * time.Millisecond)
		c.mu.Lock()
		left := len(c.queue)
		c.mu.Unlock()
		if left == 0 {
			break
		}
	}
	s.to = time.Now()
	c.mu.Lock()
	c.said = append(c.said, s)
	c.mu.Unlock()
	return s
}

// cough is a fifth of a second of noise.
func cough() []byte {
	r := mrand.New(mrand.NewPCG(1, 2))
	b := make([]byte, 10*audio.FrameSize)
	for i := range b {
		b[i] = byte(0x90 + r.IntN(0x20))
		if r.IntN(2) == 0 {
			b[i] &^= 0x80
		}
	}
	return b
}

func (c *Caller) firstLoudAfter(t time.Time) time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, f := range c.heard {
		if f.loud && f.at.After(t) {
			return f.at
		}
	}
	return time.Time{}
}

func (c *Caller) lastLoud() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, f := range slices.Backward(c.heard) {
		if f.loud {
			return f.at
		}
	}
	return time.Time{}
}

// stretches groups the agent's loud frames into the times it was talking. A pause of under 0.7s is still
// the same stretch.
func (c *Caller) stretches() (out []span, frames []int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	start := 0
	for i, f := range c.heard {
		if !f.loud {
			continue
		}
		if n := len(out); n > 0 && f.at.Sub(out[n-1].to) < 700*time.Millisecond {
			out[n-1].to = f.at
			frames[n-1] = i - start + 1
		} else {
			start = i
			out = append(out, span{from: f.at, to: f.at})
			frames = append(frames, 1)
		}
	}
	return out, frames
}

func (c *Caller) report(w io.Writer, script string, question, cut span) {
	agent, frames := c.stretches()
	t0 := question.from
	at := func(t time.Time) float64 { return t.Sub(t0).Seconds() }

	type row struct {
		t    time.Time
		text string
	}
	var rows []row
	for _, s := range c.said {
		rows = append(rows, row{s.from, "you    " + s.what})
	}
	for _, s := range agent {
		rows = append(rows, row{s.from, "agent  starts talking"}, row{s.to, "agent  stops talking"})
	}
	slices.SortFunc(rows, func(a, b row) int { return a.t.Compare(b.t) })
	for _, r := range rows {
		fmt.Fprintf(w, "%5.1fs  %s\n", at(r.t), r.text)
	}

	// The same call, drawn. One character is half a second.
	end := c.said[len(c.said)-1].to
	if n := len(agent); n > 0 && agent[n-1].to.After(end) {
		end = agent[n-1].to
	}
	cells := int(at(end)*2) + 2
	draw := func(spans []span) string {
		var b strings.Builder
		for i := range cells {
			from := t0.Add(time.Duration(i) * 500 * time.Millisecond)
			to := from.Add(500 * time.Millisecond)
			ch := "·"
			for _, s := range spans {
				if s.from.Before(to) && !s.to.Before(from) {
					ch = "█"
				}
			}
			b.WriteString(ch)
		}
		return b.String()
	}
	axis := ""
	for s := 0; s*2 < cells; s += 5 {
		axis += fmt.Sprintf("%-10s", fmt.Sprintf("%ds", s))
	}
	fmt.Fprintf(w, "\n       %s\nyou    %s\nagent  %s\n\n", strings.TrimRight(axis, " "), draw(c.said), draw(agent))

	if len(agent) == 0 {
		fmt.Fprintln(w, "The agent never said anything.")
		return
	}
	switch script {
	case "ask":
		first := agent[0]
		fmt.Fprintf(w, "You waited %.2fs for an answer.\n", first.from.Sub(question.to).Seconds())
		c.mu.Lock()
		prev := question.to
		for _, step := range []struct{ mark, what string }{
			{"turn", "making sure you'd finished"},
			{"stt", "speech to text (stand-in)"},
			{"llm", "gohelp and fakeclaude"},
			{"tts", "text to speech (stand-in)"},
		} {
			if ts := c.marks[step.mark]; len(ts) > 0 {
				fmt.Fprintf(w, "  %5.2fs  %s\n", ts[0].Sub(prev).Seconds(), step.what)
				prev = ts[0]
			}
		}
		fmt.Fprintf(w, "  %5.2fs  getting the audio to you (the line)\n", max(0, first.from.Sub(prev).Seconds()))
		c.mu.Unlock()
		fmt.Fprintf(w, "The answer is %.1fs of audio. It reached you in %.1fs.\n", float64(frames[0])*0.02, first.to.Sub(first.from).Seconds())
		var both time.Duration
		for _, s := range c.said[1:] {
			for _, a := range agent {
				both += max(0, earlier(s.to, a.to).Sub(later(s.from, a.from)))
			}
		}
		if both > 0 {
			fmt.Fprintf(w, "You and the agent were both talking for %.1fs.\n", both.Seconds())
		}
	default:
		verb := "You started interrupting"
		if script == "cough" {
			verb = "You coughed"
		}
		fmt.Fprintf(w, "%s at %.1fs.\n", verb, at(cut.from))
		for i, s := range agent {
			if s.from.Before(cut.from) && s.to.Add(700*time.Millisecond).After(cut.from) {
				fmt.Fprintf(w, "The agent kept talking for another %.2fs.\n", max(0, s.to.Sub(cut.from).Seconds()))
				if i == len(agent)-1 && s.to.Sub(cut.from) < time.Second {
					fmt.Fprintln(w, "And never said another word.")
				}
			}
		}
	}
}

func earlier(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}

func later(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}
