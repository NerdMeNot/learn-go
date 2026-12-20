// What a new *validator.Validate per call costs, against one shared value.
package main

import (
	"fmt"
	"testing"

	"github.com/go-playground/validator/v10"
)

type Signup struct {
	Email string   `validate:"required,email"`
	Name  string   `validate:"required,min=1,max=50"`
	Age   int      `validate:"required,gte=13,lte=130"`
	Tags  []string `validate:"max=5,dive,min=1,max=20"`
}

var shared = validator.New(validator.WithRequiredStructEnabled())

func main() {
	s := Signup{Email: "ada@example.com", Name: "Ada", Age: 36, Tags: []string{"math"}}
	perCall := testing.AllocsPerRun(200, func() {
		v := validator.New(validator.WithRequiredStructEnabled())
		_ = v.Struct(s)
	})
	once := testing.AllocsPerRun(200, func() {
		_ = shared.Struct(s)
	})
	fmt.Printf("validator.New() on every call: %6.0f allocations per validation\n", perCall)
	fmt.Printf("one shared *validator.Validate: %6.0f allocations per validation\n", once)
}
