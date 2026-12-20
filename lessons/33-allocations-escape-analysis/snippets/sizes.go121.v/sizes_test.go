package example

import (
	"testing"

	"example/sizes"
)

var small, large = 16, 1000 // variables, so the compiler can't treat them as constants

func TestAllocs(t *testing.T) {
	t.Log("Fixed:      ", testing.AllocsPerRun(100, func() { sizes.Fixed() }))
	t.Log("Sized(16):  ", testing.AllocsPerRun(100, func() { sizes.Sized(small) }))
	t.Log("Sized(1000):", testing.AllocsPerRun(100, func() { sizes.Sized(large) }))
	t.Log("Kept(16):   ", testing.AllocsPerRun(100, func() { sizes.Kept(small) }))
	t.Log("Large:      ", testing.AllocsPerRun(100, func() { sizes.Large() }))
}
