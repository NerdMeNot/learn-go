package example

import (
	"testing"

	"example/where"
)

var sink *int // keeps Counter's result, as a real caller would

func TestAllocs(t *testing.T) {
	t.Log("Sum:    ", testing.AllocsPerRun(100, func() { where.Sum(1, 2) }))
	t.Log("Counter:", testing.AllocsPerRun(100, func() { sink = where.Counter() }))
}
