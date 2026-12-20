package main

import "fmt"

// Backs the diagram under "Two appends, one box": the gotcha's three slices
// have the lengths and capacities shown, and share one array.
func main() {
	path := []string{"home", "ana"}
	path = append(path, "docs")
	photos := append(path, "photos")
	music := append(path, "music")

	check := func(name string, ok bool) {
		if !ok {
			panic("diagram is wrong: " + name)
		}
	}
	check("path len 3 cap 4", len(path) == 3 && cap(path) == 4)
	check("photos len 4 cap 4", len(photos) == 4 && cap(photos) == 4)
	check("music len 4 cap 4", len(music) == 4 && cap(music) == 4)
	check("one array", &path[0] == &photos[0] && &photos[0] == &music[0])
	check("fourth element", photos[3] == "music")
	fmt.Println("ok")
}
