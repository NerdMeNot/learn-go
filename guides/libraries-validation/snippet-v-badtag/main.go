// A misspelt tag compiles, and panics the first time a value of that type is validated.
package main

import (
	"fmt"

	"github.com/go-playground/validator/v10"
)

type Signup struct {
	Email string `validate:"required,emial"`
}

func main() {
	validate := validator.New()
	fmt.Println("validator built; the tags are read on the first Struct call")
	err := validate.Struct(Signup{Email: "ada@example.com"})
	fmt.Println("never printed", err)
}
