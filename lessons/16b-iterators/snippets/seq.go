package main

import (
	"fmt"
	"iter"
)

// repeat makes an iterator that hands over one song n times.
func repeat(song string, n int) iter.Seq[string] {
	return func(yield func(string) bool) {
		for range n {
			if !yield(song) {
				return
			}
		}
	}
}

func main() {
	for song := range repeat("Home", 3) {
		fmt.Println("playing:", song)
	}
}
