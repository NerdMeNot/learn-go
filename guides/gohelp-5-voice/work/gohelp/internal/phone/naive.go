package phone

import (
	"context"
	"slices"
	"time"

	"gohelp/internal/audio"
	"gohelp/internal/line"
	"gohelp/internal/speech"
)

// Naive waits for the caller to finish, then does one stage at a time: all of the speech-to-text, then all
// of the answer, then all of the text-to-speech, then it talks.
func Naive(ctx context.Context, d Deps) {
	turns := listen(d, 800*time.Millisecond, 0)
	for heard := range turns {
		d.mark("turn")

		question := speech.Transcribe(ctx, heard)
		d.mark("stt")

		reply, _ := d.Session.Answer(ctx, question, nil) // gohelp, with nobody listening to the pieces
		d.mark("llm")

		voice := speech.Synthesize(ctx, reply)
		d.mark("tts")

		play(d.Line, voice)
	}
}

func play(l *line.End, voice []byte) {
	tick := ticker()
	defer tick.Stop()
	for frame := range slices.Chunk(voice, audio.FrameSize) {
		<-tick.C // one frame every 20ms, like a microphone
		l.Write(frame)
	}
}
