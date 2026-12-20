// Package lint has the same two mistakes in three files: an unused function and a
// Printf verb that does not fit its argument.
package lint

import "fmt"

func unusedA() {}

// A formats a name with the wrong verb.
func A(name string) string { return fmt.Sprintf("%d", name) }
