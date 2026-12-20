package main

import "fmt"

type Folder struct {
	Songs  []string
	Inside []Folder
}

func walk(f Folder, yield func(string) bool) {
	for _, song := range f.Songs {
		if !yield(song) {
			return
		}
	}
	for _, sub := range f.Inside {
		walk(sub, yield)
	}
}

func main() {
	music := Folder{Inside: []Folder{
		{Songs: []string{"Sunrise", "Slow Train"}},
		{Songs: []string{"Home"}},
	}}
	all := func(yield func(string) bool) { walk(music, yield) }

	for song := range all {
		fmt.Println("playing:", song)
		if song == "Slow Train" {
			break
		}
	}
}
