package main

import (
	"fmt"
	"strings"
)

// Level is how enthusiastic a greeting is.
type Level int

//go:generate go tool stringer -type=Level -linecomment

const (
	Calm Level = iota // calm
	Warm              // warm
	Loud              // loud
)

// ParseLevel turns "calm", "warm" or "loud" into a Level.
func ParseLevel(s string) (Level, error) {
	for l := Calm; l <= Loud; l++ {
		if l.String() == s {
			return l, nil
		}
	}
	return 0, fmt.Errorf("unknown level %q", s)
}

// Greet greets name at level l.
func Greet(name string, l Level) string {
	switch l {
	case Warm:
		return "Hello, " + name + "! Good to see you."
	case Loud:
		return strings.ToUpper("hello, " + name + "!")
	default:
		return "Hello, " + name + "."
	}
}
