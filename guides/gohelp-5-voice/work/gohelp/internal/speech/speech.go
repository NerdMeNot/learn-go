// Package speech stands in for the two services a voice agent needs besides the model: speech-to-text
// (turns the caller's voice into words) and text-to-speech (turns the answer back into a voice).
//
// Neither is real. Each one waits for a delay chosen below, then returns something it already knew:
//
//   - speech-to-text has the caller's recordings and recognises which one it was just handed, by looking for
//     a short stretch from the middle of each. It would not understand anything else.
//   - text-to-speech does not talk. It makes a hum: one burst of tone per word, as long as that word takes
//     to say, with a gap between the words. The hum is what a speaker's audio looks like to everything
//     downstream (it has loud bits and quiet bits and 20ms frames), which is all the timing story needs.
//
// The model is not here: that is gohelp's own agent, talking to fakeclaude.
package speech

import (
	"bytes"
	"context"
	"embed"
	"encoding/base64"
	"math"
	"slices"
	"strings"
	"time"

	"gohelp/internal/audio"
)

const (
	// Speech to text.
	TranscribeAll  = 700 * time.Millisecond // hand it the whole recording afterwards
	TranscribeTail = 150 * time.Millisecond // it was listening live, and only has to finish off

	// Text to speech.
	FirstSound = 250 * time.Millisecond // before the first audio comes out
	Speed      = 6                      // and then it makes audio 6x faster than you can say it

	// How long the hum takes to say something.
	perLetter = 70 * time.Millisecond
)

// The model's delays are not here: they are fakeclaude's, set in scenarios/voice-*.json
// (slow_headers 500ms before the first word, then gap_ms 40 between words).

//go:embed clips/*.b64
var clipFiles embed.FS

// Said is what each recording says.
var Said = map[string]string{
	"goroutine": "What is a goroutine?",
	"channel":   "No wait, what is a channel?",
	"hello":     "Hello? Is anyone there?",
	"thanks":    "Great, thanks, bye!",
	"safe":      "Is a channel",
	"toclose":   "safe to close",
	"twice":     "twice?",
}

// Clip returns a recording's samples.
func Clip(name string) []byte {
	text, err := clipFiles.ReadFile("clips/" + name + ".b64")
	if err != nil {
		panic(err)
	}
	b, err := base64.StdEncoding.DecodeString(string(text))
	if err != nil {
		panic(err)
	}
	return b
}

// sleep waits, unless ctx is cancelled first. It reports whether it got to finish.
func sleep(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return true
	case <-ctx.Done():
		return false
	}
}

// ---- speech to text

// words cheats: it has the recordings, so it looks for them in the audio.
func words(heard []byte) string {
	type hit struct {
		at   int
		text string
	}
	var hits []hit
	for name, said := range Said {
		c := Clip(name)
		mid := len(c)/2 - 160
		if at := bytes.Index(heard, c[mid:mid+320]); at >= 0 {
			hits = append(hits, hit{at, said})
		}
	}
	slices.SortFunc(hits, func(a, b hit) int { return a.at - b.at })
	var said []string
	for _, h := range hits {
		said = append(said, h.text)
	}
	return strings.Join(said, " ")
}

// Transcribe takes a whole recording, after the fact, and returns the words in it.
func Transcribe(ctx context.Context, heard []byte) string {
	if !sleep(ctx, TranscribeAll) {
		return ""
	}
	return words(heard)
}

// Finish is what a streaming transcriber does at the end of a turn. It has been transcribing while the
// caller talked, so there is only the last bit left.
func Finish(ctx context.Context, heard []byte) string {
	if !sleep(ctx, TranscribeTail) {
		return ""
	}
	return words(heard)
}

// ---- text to speech

// hum is how a sentence sounds: a burst of tone for each word, a short gap between words, a breath at the end.
func hum(sentence string) []byte {
	var b []byte
	phase := 0.0
	for _, w := range strings.Fields(sentence) {
		pitch := 120 + 25*float64(len(w)%5) // a different note for different words
		n := int(perLetter * time.Duration(len(w)) * audio.Rate / time.Second)
		for i := range n {
			env := math.Min(1, math.Min(float64(i), float64(n-i))/80) // fade in and out so words do not click
			phase += 2 * math.Pi * pitch / audio.Rate
			b = append(b, audio.Encode(int(7000*env*math.Sin(phase))))
		}
		b = slices.Concat(b, bytes.Repeat([]byte{0xff}, int(perLetter*audio.Rate/time.Second)))
	}
	for len(b)%audio.FrameSize != 0 || len(b) < audio.FrameSize*8 { // a breath at the end, to a whole frame
		b = append(b, 0xff)
	}
	return b
}

// Synthesize returns audio for the whole text, once all of it has been made.
func Synthesize(ctx context.Context, text string) []byte {
	var all []byte
	for _, s := range Split(text) {
		all = append(all, hum(s)...)
	}
	if !sleep(ctx, FirstSound+audio.Length(all)/Speed) {
		return nil
	}
	return all
}

// Speak takes sentences as they arrive and returns audio as it is made, 20ms at a time. The audio comes
// out of the voice at Speed times real time, which is a problem for whoever is on the other end.
func Speak(ctx context.Context, sentences <-chan string) <-chan []byte {
	out := make(chan []byte, 3000)
	go func() {
		defer close(out)
		for sentence := range sentences {
			if !sleep(ctx, FirstSound) {
				return
			}
			for frame := range slices.Chunk(hum(sentence), audio.FrameSize) {
				out <- frame
				if !sleep(ctx, audio.FrameTime/Speed) {
					return
				}
			}
		}
	}()
	return out
}

// ---- sentences

func endsSentence(piece string) bool {
	p := strings.TrimSpace(piece)
	return strings.HasSuffix(p, ".") || strings.HasSuffix(p, "!") || strings.HasSuffix(p, "?")
}

// Split cuts text into sentences. (It is as naive as it looks: "e.g." would end one.)
func Split(text string) []string {
	var s Sentences
	var out []string
	for w := range strings.SplitAfterSeq(text, " ") {
		if sentence, ok := s.Push(w); ok {
			out = append(out, sentence)
		}
	}
	if sentence, ok := s.Flush(); ok {
		out = append(out, sentence)
	}
	return out
}

// Sentences collects the pieces of an answer (the model writes a word at a time) and hands back each
// sentence as soon as it is whole.
type Sentences struct{ cur strings.Builder }

// Push adds a piece. When the piece finishes a sentence, it returns it.
func (s *Sentences) Push(piece string) (string, bool) {
	s.cur.WriteString(piece)
	if !endsSentence(piece) {
		return "", false
	}
	return s.Flush()
}

// Flush returns whatever is left, as a sentence, when the answer is over.
func (s *Sentences) Flush() (string, bool) {
	t := strings.TrimSpace(s.cur.String())
	s.cur.Reset()
	return t, t != ""
}
