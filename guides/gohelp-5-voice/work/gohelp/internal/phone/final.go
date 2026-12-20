package phone

import (
	"context"
	"time"
)

// Final is Barge with two numbers changed. A noise has to last 300ms before it counts as somebody talking
// (so a cough does not cut the answer off), and half a second of quiet is enough to count as finished.
func Final(ctx context.Context, d Deps) { serve(ctx, d, 500*time.Millisecond, 300*time.Millisecond) }
