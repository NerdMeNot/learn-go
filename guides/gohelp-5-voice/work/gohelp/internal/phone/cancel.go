package phone

import (
	"context"
	"time"

	"gohelp/internal/speech"
	"gohelp/internal/turn"
)

// Cancel listens while it talks. When the caller starts, it stops the model (the seam does that, and
// promises that no word of the old answer will arrive) and the voice. It forgets the speaker.
func Cancel(ctx context.Context, d Deps) {
	det := turn.New(800*time.Millisecond, 0)
	stop := func() {}               // cancels whatever we are saying. nothing, so far
	finished := make(chan struct{}) // closed when we have stopped saying it
	close(finished)

	for frame := range d.Line.In {
		switch e := det.Push(frame); e.Kind {
		case turn.Started: // they have opened their mouth
			d.mark("cancel")
			d.Resp.Interrupt() // the model: no more words, and gohelp forgets the question
			stop()             // the voice: no more audio is made

		case turn.Ended: // they have finished. our go.
			d.mark("turn")
			<-finished // one voice at a time

			var vctx context.Context
			vctx, stop = context.WithCancel(ctx)
			done := make(chan struct{})
			finished = done
			go func() {
				defer close(done)
				question := speech.Finish(vctx, e.Audio)
				d.mark("stt")
				if question == "" { // a cough: no words, so nothing to answer
					return
				}
				tick := ticker()
				defer tick.Stop()
				for frame := range d.say(vctx, question) {
					<-tick.C
					d.Line.Write(frame)
				}
			}()
		}
	}
	stop()
}
