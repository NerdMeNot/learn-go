package phone

import (
	"context"
	"time"

	"gohelp/internal/speech"
)

// Paced is Stream with the clock put back: the sender of audio is the one who keeps time.
func Paced(ctx context.Context, d Deps) {
	turns := listen(d, 800*time.Millisecond, 0)
	for heard := range turns {
		d.mark("turn")

		question := speech.Finish(ctx, heard)
		d.mark("stt")

		tick := ticker()
		for frame := range d.say(ctx, question) {
			<-tick.C // we are the microphone now
			d.Line.Write(frame)
		}
		tick.Stop()
	}
}
