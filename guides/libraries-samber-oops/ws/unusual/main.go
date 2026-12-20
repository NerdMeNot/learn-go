package main

import (
	"errors"
	"fmt"

	"github.com/samber/oops"
)

func mayFail() error { return nil }

func main() {
	// Wrapping nil gives back nil, so a function can end with one return.
	err := oops.In("demo").Wrapf(mayFail(), "may fail")
	fmt.Println("Wrap of nil is nil:", err == nil)

	// A builder is a value. Branching from one gives independent errors.
	base := oops.In("service").User("user-123")
	read := base.With("op", "read").Wrap(errors.New("disk read failed"))
	write := base.With("op", "write").Wrap(errors.New("disk full"))
	for _, e := range []error{read, write} {
		oe, _ := oops.AsOops(e)
		id, _ := oe.User()
		fmt.Println(oe.Domain(), id, oe.Context())
	}

	// A panic comes back as an error.
	err = oops.Code("panic").Recover(func() {
		var m map[string]int
		m["a"] = 1
	})
	oe, _ := oops.AsOops(err)
	fmt.Printf("recovered: %v (code %v)\n", err, oe.Code())

	// An assertion is a panic with a message, so Recover catches it too.
	err = oops.Recover(func() {
		oops.Assertf(2+2 == 5, "arithmetic broke, got %d", 2+2)
	})
	fmt.Println("assert:", err)
}
