package example

import (
	"testing"

	"example/counter"
)

var sink func() int

func TestAllocs(t *testing.T) {
	t.Log("Next: ", testing.AllocsPerRun(100, func() { sink = counter.Next() }))
	t.Log("Twice:", testing.AllocsPerRun(100, func() { counter.Twice() }))
}
