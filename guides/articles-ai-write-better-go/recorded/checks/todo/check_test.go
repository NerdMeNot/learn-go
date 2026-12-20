package main

import "testing"

func TestMarkDone(t *testing.T) {
	td := Todo{ID: 1, Title: "x"}
	td.MarkDone()
	if !td.Done {
		t.Fatal("MarkDone did not mark the todo done")
	}
}
