package poll

import (
	"testing"
	"time"
)

func TestPoll(t *testing.T) {
	stopped := make(chan struct{})
	ctx := t.Context() // canceled when the test ends, before its Cleanup functions run
	go Poll(ctx, time.Millisecond, func() {}, stopped)
	t.Cleanup(func() {
		<-stopped // the poller has seen the cancel and returned
		t.Log("cleanup: poller stopped, context error:", ctx.Err())
	})
	t.Log("test body done, context error:", ctx.Err())
}
