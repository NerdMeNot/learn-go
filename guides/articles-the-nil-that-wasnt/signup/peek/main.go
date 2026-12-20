// An error variable is two numbers side by side in memory. This prints them.
// Fine for looking. Don't ship anything that uses unsafe to do this.
package main

import (
	"fmt"
	"unsafe"
)

type ValidationError struct{ Message string }

func (e *ValidationError) Error() string { return e.Message }

func peek(label string, err error) {
	slots := *(*[2]uintptr)(unsafe.Pointer(&err))
	fmt.Printf("%s\n    type: %-12s value: %-12s err == nil: %v\n\n",
		label, show(slots[0]), show(slots[1]), err == nil)
}

func show(slot uintptr) string {
	if slot == 0 {
		return "(empty)"
	}
	return fmt.Sprintf("%x", slot)
}

func main() {
	var err error
	peek("var err error", err)

	err = &ValidationError{"please enter your email"}
	peek(`err = &ValidationError{"please enter your email"}`, err)

	var problem *ValidationError // a nil pointer
	err = problem
	peek("err = problem   // problem is nil", err)
}
