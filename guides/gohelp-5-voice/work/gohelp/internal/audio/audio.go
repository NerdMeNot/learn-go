// Package audio knows just enough about telephone audio to listen to it and to make some.
//
// A phone line carries 8,000 samples a second, one byte each, in a format called mu-law (the "U" in PCMU).
// The line is cut into frames of 20 milliseconds, so a frame is 160 bytes and there are fifty a second.
package audio

import "time"

const (
	Rate      = 8000                  // samples per second
	FrameSize = 160                   // bytes per frame: 20ms of sound
	FrameTime = 20 * time.Millisecond // how long a frame lasts
)

// Sample turns one byte of mu-law into an ordinary number between -32124 and 32124.
// This is all of G.711 decoding.
func Sample(b byte) int {
	b = ^b
	n := (int(b&0x0f)<<3 + 132) << (b >> 4 & 7)
	if b&0x80 != 0 {
		return 132 - n
	}
	return n - 132
}

// Encode is the other way: a number between -32124 and 32124 becomes one byte.
func Encode(s int) byte {
	const bias, clip = 132, 32635
	sign := byte(0)
	if s < 0 {
		s, sign = -s, 0x80
	}
	s = min(s, clip) + bias
	exp := 7
	for mask := 0x4000; s&mask == 0 && exp > 0; mask >>= 1 {
		exp--
	}
	mant := byte(s>>(exp+3)) & 0x0f
	return ^(sign | byte(exp)<<4 | mant)
}

// Level is how loud a frame is: the average distance of its samples from zero.
func Level(frame []byte) int {
	if len(frame) == 0 {
		return 0
	}
	sum := 0
	for _, b := range frame {
		s := Sample(b)
		sum += max(s, -s)
	}
	return sum / len(frame)
}

// Loud reports whether there's probably somebody talking in this frame.
func Loud(frame []byte) bool { return Level(frame) > 500 }

// Silence is a frame with nothing in it. (In mu-law, zero is 0xff.)
func Silence() []byte {
	f := make([]byte, FrameSize)
	for i := range f {
		f[i] = 0xff
	}
	return f
}

// Length is how long some audio lasts.
func Length(b []byte) time.Duration { return time.Duration(len(b)) * time.Second / Rate }
