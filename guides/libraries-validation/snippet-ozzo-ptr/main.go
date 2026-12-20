// ozzo-validation finds a field by its address: pass a copy and it cannot.
package main

import (
	"errors"
	"fmt"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type Signup struct {
	Name string
	Age  int
}

func main() {
	s := Signup{Name: "", Age: 36}

	name := s.Name // a copy, not the field
	err := validation.ValidateStruct(&s,
		validation.Field(&name, validation.Required),
	)
	var ie validation.InternalError
	fmt.Printf("a copy of the field: %v (InternalError: %v)\n", err, errors.As(err, &ie))

	err = validation.ValidateStruct(&s,
		validation.Field(&s.Name, validation.Required),
	)
	fmt.Printf("the field itself:    %v (InternalError: %v)\n", err, errors.As(err, &ie))
}
