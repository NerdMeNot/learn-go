// Four things go-playground/validator does that the tags do not make obvious.
package main

import (
	"fmt"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New(validator.WithRequiredStructEnabled())

func show(label string, v any) {
	err := validate.Struct(v)
	if err == nil {
		fmt.Printf("%-34s ok\n", label)
		return
	}
	fmt.Printf("%-34s %v\n", label, err)
}

// 1. required means "not the zero value", so 0 counts as missing.
type Order struct {
	Quantity int `validate:"required,gte=0"`
}

// 1b. A pointer tells "missing" (nil) from "zero" (a pointer to 0).
type OrderPtr struct {
	Quantity *int `validate:"required,gte=0"`
}

// 2. Elements of a slice are checked only after dive.
type Line struct {
	SKU string `validate:"required"`
}
type Cart struct {
	Lines []Line `validate:"min=1"`
}
type CartDive struct {
	Lines []Line `validate:"min=1,dive"`
}

// 3. Tags run left to right: omitempty must come first.
type Contact struct {
	Email string `validate:"email,omitempty"`
}
type ContactFirst struct {
	Email string `validate:"omitempty,email"`
}

// 4. Unexported fields are skipped, whatever their tags say.
type Account struct {
	Name  string `validate:"required"`
	email string `validate:"required,email"`
}

func main() {
	zero := 0
	show("Order{Quantity: 0}", Order{Quantity: 0})
	show("OrderPtr{Quantity: &zero}", OrderPtr{Quantity: &zero})
	show("OrderPtr{} (missing)", OrderPtr{})
	show("Cart, a line with no SKU", Cart{Lines: []Line{{SKU: ""}}})
	show("CartDive, a line with no SKU", CartDive{Lines: []Line{{SKU: ""}}})
	show(`Contact{Email: ""} email,omitempty`, Contact{})
	show(`ContactFirst{Email: ""}`, ContactFirst{})
	show(`Account{email: "not-an-email"}`, Account{Name: "Ada", email: "not-an-email"})
}
