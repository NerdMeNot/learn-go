// go-playground/validator: the rules are struct tags, checked by one shared *validator.Validate.
package main

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/go-playground/validator/v10"
)

type Signup struct {
	Email string   `json:"email" validate:"required,email"`
	Name  string   `json:"name" validate:"required,min=1,max=50"`
	Age   int      `json:"age" validate:"required,gte=13,lte=130"`
	Tags  []string `json:"tags" validate:"max=5,dive,min=1,max=20"`
}

// One Validate for the whole program: it caches what it learns about each struct type.
var validate = validator.New(validator.WithRequiredStructEnabled())

func check(body []byte) []string {
	var s Signup
	if err := json.Unmarshal(body, &s); err != nil {
		return []string{"bad JSON: " + err.Error()}
	}
	err := validate.Struct(s)
	var verrs validator.ValidationErrors
	if errors.As(err, &verrs) {
		return strings.Split(verrs.Error(), "\n")
	}
	if err != nil {
		return []string{err.Error()}
	}
	return nil
}

func main() { demo(check) }
