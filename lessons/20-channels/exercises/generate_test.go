package gen

import (
	"slices"
	"testing"
	"time"
)

// collect ranges over ch, and fails the test if the channel is not closed in time.
func collect(t *testing.T, ch <-chan string) []string {
	t.Helper()
	var got []string
	timeout := time.After(time.Second)
	for {
		select {
		case w, ok := <-ch:
			if !ok {
				return got
			}
			got = append(got, w)
		case <-timeout:
			t.Fatalf("after %v the channel was still open: was it closed?", got)
		}
	}
}

func TestGenerate(t *testing.T) {
	words := []string{"share", "memory", "by", "communicating"}
	if got := collect(t, Generate(words)); !slices.Equal(got, words) {
		t.Errorf("got %v; want %v", got, words)
	}
}

func TestGenerateEmpty(t *testing.T) {
	if got := collect(t, Generate(nil)); len(got) != 0 {
		t.Errorf("Generate(nil) delivered %v; want nothing, and a closed channel", got)
	}
}

func TestGenerateReturnsAtOnce(t *testing.T) {
	done := make(chan struct{})
	go func() {
		Generate([]string{"a", "b"}) // nobody receives
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Generate blocked: send from a goroutine, not from Generate itself")
	}
}
