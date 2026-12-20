package main

import (
	"fmt"

	"github.com/samber/oops"
)

func main() {
	err := oops.
		With("user_id", 42, "retry").
		With(404, "not found").
		With("ok", true).
		Errorf("lookup failed")

	oe, _ := oops.AsOops(err)
	fmt.Println(oe.Context())
}
