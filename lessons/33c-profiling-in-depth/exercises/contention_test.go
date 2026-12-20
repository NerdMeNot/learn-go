package profiling

import (
	"runtime"
	"runtime/pprof"
	"sync"
	"testing"
	"time"
)

func contend() {
	var mu sync.Mutex
	var wg sync.WaitGroup
	mu.Lock()
	wg.Go(func() { mu.Lock(); mu.Unlock() })
	time.Sleep(20 * time.Millisecond)
	mu.Unlock()
	wg.Wait()
}

func TestEnableContention(t *testing.T) {
	restore := EnableContention()
	if got := runtime.SetMutexProfileFraction(-1); got != 1 { // -1 only reads it
		t.Errorf("mutex profile fraction = %d, want 1", got)
	}
	contend()
	if pprof.Lookup("mutex").Count() == 0 || pprof.Lookup("block").Count() == 0 {
		t.Error("a contended lock left the mutex or block profile empty")
	}
	restore()
	if got := runtime.SetMutexProfileFraction(-1); got != 0 {
		t.Errorf("after restore, mutex profile fraction = %d, want 0 (the default)", got)
	}
}
