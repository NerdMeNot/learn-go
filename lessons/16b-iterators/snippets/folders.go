package main

import "fmt"

type Folder struct {
	Songs  []string
	Inside []Folder
}

// walk now answers too: false means "stop everything".
func walk(f Folder, yield func(string) bool) bool {
	for _, song := range f.Songs {
		if !yield(song) {
			return false
		}
	}
	for _, sub := range f.Inside {
		if !walk(sub, yield) {
			return false
		}
	}
	return true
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
	fmt.Println("music off")
}
