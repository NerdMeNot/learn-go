// What Add does when the numbers don't add up. Errors come back from Add, and
// this program is the only thing here that reads them.
package main

import (
	"fmt"

	"github.com/schollz/progressbar/v3"
)

func main() {
	// A folder with nothing in it: max is 0.
	empty := progressbar.Default(0, "empty folder")
	fmt.Println("max 0, Add(1):", empty.Add(1))

	// The rest use a silent bar, so only the errors show.
	bar := progressbar.DefaultSilent(2, "one at a time")
	for i := 1; i <= 3; i++ {
		fmt.Printf("max 2, Add(1) #%d: %v\n", i, bar.Add(1))
	}

	jump := progressbar.DefaultSilent(2, "one big jump")
	fmt.Println("max 2, Add(5):", jump.Add(5))
	fmt.Println("finished?", jump.IsFinished())
}
