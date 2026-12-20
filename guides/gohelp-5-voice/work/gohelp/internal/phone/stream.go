package phone

import (
	"context"
	"time"

	"gohelp/internal/speech"
)

// Stream starts each stage as soon as the one before it has something to hand over: the model's words go to the
// voice a sentence at a time, and the voice's frames go to the line as they are made. It has also forgotten
// something, which Paced puts back.
func Stream(ctx context.Context, d Deps) {
	turns := listen(d, 800*time.Millisecond, 0)
	for heard := range turns {
		d.mark("turn")

		question := speech.Finish(ctx, heard) // the transcriber has been listening all along
		d.mark("stt")

		for frame := range d.say(ctx, question) {
			d.Line.Write(frame)
		}
	}
}
