package main

//go:generate go tool stringer -type=Color

// Color is a traffic-light colour. The values now start at 1, so the zero Color means
// "unset"; color_string.go was generated before that change.
type Color int

const (
	Red Color = iota + 1
	Amber
	Green
)
