package main

import (
	"fmt"
	"iter"
	"slices"
)

// skipAds hands on every song from songs, except the adverts.
func skipAds(songs iter.Seq[string]) iter.Seq[string] {
	return func(yield func(string) bool) {
		for song := range songs {
			if song == "advert" {
				continue
			}
			if !yield(song) {
				return
			}
		}
	}
}

func main() {
	radio := slices.Values([]string{"Sunrise", "advert", "Slow Train", "advert", "Home"})

	for song := range skipAds(radio) {
		fmt.Println("playing:", song)
	}
}
