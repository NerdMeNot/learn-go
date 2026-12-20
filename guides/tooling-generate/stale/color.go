package main

//go:generate go tool stringer -type=Color

// Color is a traffic-light colour. Blue was added after color_string.go was generated.
type Color int

const (
	Red Color = iota
	Amber
	Green
	Blue
)
