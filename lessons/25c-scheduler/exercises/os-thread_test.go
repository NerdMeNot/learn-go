package osthread

import (
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// threadID names the OS thread the caller is on. Linux shows it as /proc/thread-self;
// elsewhere it returns "" and the thread check is skipped.
func threadID() string {
	id, _ := os.Readlink("/proc/thread-self")
	return id
}

func TestDoRunsBeforeReturning(t *testing.T) {
	th := New()
	defer th.Close()
	ran := false
	th.Do(func() { ran = true })
	if !ran {
		t.Fatal("Do returned before f ran")
	}
}

func TestOneThreadOneAtATime(t *testing.T) {
	th := New()
	defer th.Close()
	var mu sync.Mutex
	ids := map[string]bool{}
	var inside, overlaps atomic.Int32
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			for range 10 {
				th.Do(func() {
					if inside.Add(1) > 1 {
						overlaps.Add(1)
					}
					time.Sleep(100 * time.Microsecond) // give other goroutines a chance to wake up
					mu.Lock()
					ids[threadID()] = true
					mu.Unlock()
					inside.Add(-1)
				})
			}
		})
	}
	wg.Wait()
	if n := overlaps.Load(); n > 0 {
		t.Fatalf("%d calls ran while another was running; want one at a time", n)
	}
	if threadID() == "" {
		t.Skip("no /proc/thread-self here: cannot see which thread ran each call")
	}
	if len(ids) != 1 {
		t.Fatalf("calls ran on %d different OS threads, want 1: lock the goroutine with runtime.LockOSThread", len(ids))
	}
}

// settled waits up to a second for the goroutine count to fall to want: a goroutine that
// has signalled it is done may need a moment more to exit.
func settled(want int) int {
	n := runtime.NumGoroutine()
	for i := 0; i < 100 && n > want; i++ {
		time.Sleep(10 * time.Millisecond)
		n = runtime.NumGoroutine()
	}
	return n
}

func TestCloseStopsTheGoroutine(t *testing.T) {
	before := runtime.NumGoroutine()
	th := New()
	th.Do(func() {})
	th.Close()
	if after := settled(before); after > before {
		t.Fatalf("goroutines: %d before New, %d after Close; Close must wait for the goroutine to return", before, after)
	}
}
