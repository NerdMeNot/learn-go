package sse

import (
	"errors"
	"strings"
	"testing"
)

func TestRead(t *testing.T) {
	in := ": a comment\nevent: ping\ndata: {}\n\nevent: content_block_delta\ndata: {\"a\":\ndata: 1}\n\nevent: half\ndata: never finished"
	var got []Event
	if err := Read(strings.NewReader(in), func(e Event) error { got = append(got, e); return nil }); err != nil {
		t.Fatal(err)
	}
	want := []Event{{"ping", "{}"}, {"content_block_delta", "{\"a\":\n1}"}}
	if len(got) != len(want) {
		t.Fatalf("got %d events %v, want %d (the unfinished one must be dropped)", len(got), got, len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("event %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestReadStopsOnError(t *testing.T) {
	stop := errors.New("stop")
	calls := 0
	err := Read(strings.NewReader("data: 1\n\ndata: 2\n\n"), func(Event) error { calls++; return stop })
	if err != stop || calls != 1 {
		t.Errorf("err=%v calls=%d, want the callback's error after one call", err, calls)
	}
}

func TestCRLF(t *testing.T) {
	var n int
	Read(strings.NewReader("event: x\r\ndata: y\r\n\r\n"), func(e Event) error {
		n++
		if e.Name != "x" || e.Data != "y" {
			t.Errorf("got %+v", e)
		}
		return nil
	})
	if n != 1 {
		t.Errorf("n=%d", n)
	}
}
