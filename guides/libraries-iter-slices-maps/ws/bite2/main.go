// Delete one item, and forget to keep the result.
package main

import (
	"fmt"
	"slices"
)

func main() {
	todo := []string{"wake", "email", "lunch", "sleep"}
	slices.Delete(todo, 1, 2)
	fmt.Printf("result thrown away: %d items %q\n", len(todo), todo)

	todo = []string{"wake", "email", "lunch", "sleep"}
	todo = slices.Delete(todo, 1, 2)
	fmt.Printf("result kept:        %d items %q\n", len(todo), todo)
}
