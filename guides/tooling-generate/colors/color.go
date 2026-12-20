package main

//go:generate go tool stringer -type=Color

// Color is a traffic-light colour.
type Color int

const (
	Red Color = iota
	Amber
	Green
)
