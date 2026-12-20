package example

import (
	"testing"

	"example/cache"
)

func TestAllocs(t *testing.T) {
	t.Log("Lookup:", testing.AllocsPerRun(100, func() { cache.Lookup("go") }))
}
