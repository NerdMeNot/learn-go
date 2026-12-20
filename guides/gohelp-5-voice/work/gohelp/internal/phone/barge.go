package phone

import (
	"context"
	"time"

	"gohelp/internal/speech"
	"gohelp/internal/turn"
)

// Barge is Cancel, with the one change that matters: the speaker hears the cancel too.
func Barge(ctx context.Context, d Deps) { serve(ctx, d, 800*time.Millisecond, 0) }

// serve answers the call. patience is how long a quiet has to last before we decide the caller has finished;
// minSpeech is how long a noise has to last before we decide the caller has started.
func serve(ctx context.Context, d Deps, patience, minSpeech time.Duration) {
	det := turn.New(patience, minSpeech)
	stop := func() {}
	finished := make(chan struct{})
	close(finished)

	for frame := range d.Line.In {
		switch e := det.Push(frame); e.Kind {
		case turn.Started:
			d.mark("cancel")
			d.Resp.Interrupt()
			stop()

		case turn.Ended:
			d.mark("turn")
			<-finished

			var vctx context.Context
			vctx, stop = context.WithCancel(ctx)
			done := make(chan struct{})
			finished = done
			go func() {
				defer close(done)
				question := speech.Finish(vctx, e.Audio)
				d.mark("stt")
				if question == "" {
					return
				}
				tick := ticker()
				defer tick.Stop()
				for frame := range d.say(vctx, question) {
					select {
					case <-vctx.Done(): // cut!
						return
					case <-tick.C:
						d.Line.Write(frame)
					}
				}
			}()
		}
	}
	stop()
}
