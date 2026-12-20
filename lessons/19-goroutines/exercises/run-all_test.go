package runall

import (
	"strings"
	"sync/atomic"
	"testing"
)

func TestRunAllNoPanics(t *testing.T) {
	var ran atomic.Int32
	task := func() { ran.Add(1) }
	errs := RunAll([]func(){task, task, task})
	if len(errs) != 3 {
		t.Fatalf("got %d errors; want one entry per task (3)", len(errs))
	}
	for i, err := range errs {
		if err != nil {
			t.Errorf("errs[%d] = %v; want nil", i, err)
		}
	}
	if ran.Load() != 3 {
		t.Errorf("%d of 3 tasks ran before RunAll returned", ran.Load())
	}
}

func TestRunAllPanics(t *testing.T) {
	errs := RunAll([]func(){
		func() {},
		func() { panic("disk full") },
		func() {
			var m map[string]int
			m["x"] = 1 // a runtime panic: assignment to entry in nil map
		},
	})
	if len(errs) != 3 {
		t.Fatalf("got %d errors; want 3", len(errs))
	}
	if errs[0] != nil {
		t.Errorf("errs[0] = %v; want nil", errs[0])
	}
	if errs[1] == nil || !strings.Contains(errs[1].Error(), "disk full") {
		t.Errorf("errs[1] = %v; want an error mentioning %q", errs[1], "disk full")
	}
	if errs[2] == nil || !strings.Contains(errs[2].Error(), "nil map") {
		t.Errorf("errs[2] = %v; want an error mentioning the nil map", errs[2])
	}
}

func TestRunAllEmpty(t *testing.T) {
	if errs := RunAll(nil); len(errs) != 0 {
		t.Errorf("RunAll(nil) = %v; want no errors", errs)
	}
}
