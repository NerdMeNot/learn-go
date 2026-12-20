// Turning validator's FieldErrors into messages for the client: the JSON name of the
// field, and a sentence per tag.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

type Signup struct {
	Email string   `json:"email" validate:"required,email"`
	Name  string   `json:"name" validate:"required,min=1,max=50"`
	Age   int      `json:"age" validate:"required,gte=13,lte=130"`
	Tags  []string `json:"tags" validate:"max=5,dive,min=1,max=20"`
}

var validate = newValidate()

func newValidate() *validator.Validate {
	v := validator.New(validator.WithRequiredStructEnabled())
	// Report fields by their JSON name ("email"), not the Go one ("Email").
	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "-" {
			return ""
		}
		return name
	})
	return v
}

// message says what one broken rule means, in words a client can show.
func message(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "is required"
	case "email":
		return fmt.Sprintf("%q is not an email address", fe.Value())
	case "min":
		if fe.Param() == "1" {
			return "must not be empty"
		}
		return "must be at least " + fe.Param() + " characters"
	case "max":
		if fe.Kind() == reflect.Slice {
			return "must have at most " + fe.Param() + " items"
		}
		return "must be at most " + fe.Param() + " characters"
	case "gte", "lte":
		return fmt.Sprintf("must be between 13 and 130, got %v", fe.Value())
	}
	return "fails " + fe.Tag()
}

func check(body []byte) []string {
	var s Signup
	if err := json.Unmarshal(body, &s); err != nil {
		return []string{"bad JSON: " + err.Error()}
	}
	var verrs validator.ValidationErrors
	if err := validate.Struct(s); errors.As(err, &verrs) {
		var out []string
		for _, fe := range verrs {
			// Namespace is "Signup.tags[1]"; drop the struct's own name.
			_, path, _ := strings.Cut(fe.Namespace(), ".")
			out = append(out, path+": "+message(fe))
		}
		return out
	} else if err != nil {
		return []string{err.Error()}
	}
	return nil
}

func main() { demo(check) }
