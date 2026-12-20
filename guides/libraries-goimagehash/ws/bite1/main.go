// Distance across two kinds of hash: what comes back, and what happens when the
// error is thrown away the way the README's example does.
package main

import (
	"fmt"

	"example.com/imghash/scene"
	"github.com/corona10/goimagehash"
)

func main() {
	harbour := scene.Render(scene.Harbour, 600, 400)
	night := scene.Render(scene.Night, 600, 400)

	// Last year's database holds average hashes. This year's code makes difference hashes.
	stored, _ := goimagehash.AverageHash(harbour)
	fresh, _ := goimagehash.DifferenceHash(night)

	dist, err := stored.Distance(fresh)
	fmt.Println("distance:", dist, "error:", err)

	if dist <= 10 {
		fmt.Println("near-duplicate, skipping the upload")
	}

	// The same two pictures, hashed the same way.
	fresh, _ = goimagehash.AverageHash(night)
	dist, err = stored.Distance(fresh)
	fmt.Println("distance:", dist, "error:", err)
}
