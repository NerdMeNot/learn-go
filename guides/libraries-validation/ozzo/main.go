// ozzo-validation: the rules are Go code, in a Validate method, with no struct tags.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
)

type Signup struct {
	Email string   `json:"email"`
	Name  string   `json:"name"`
	Age   int      `json:"age"`
	Tags  []string `json:"tags"`
}

// Validate makes Signup a validation.Validatable.
func (s Signup) Validate() error {
	return validation.ValidateStruct(&s,
		validation.Field(&s.Email, validation.Required, is.Email),
		validation.Field(&s.Name, validation.Required, validation.RuneLength(1, 50)),
		validation.Field(&s.Age, validation.Required, validation.Min(13), validation.Max(130)),
		validation.Field(&s.Tags, validation.Length(0, 5),
			validation.Each(validation.Required, validation.RuneLength(1, 20))),
	)
}

func check(body []byte) []string {
	var s Signup
	if err := json.Unmarshal(body, &s); err != nil {
		return []string{"bad JSON: " + err.Error()}
	}
	err := s.Validate()
	var verrs validation.Errors // a map: JSON field name -> error
	if errors.As(err, &verrs) {
		var out []string
		for field, e := range verrs {
			out = append(out, fmt.Sprintf("%s: %v", field, e))
		}
		sort.Strings(out) // map order is random
		return out
	}
	if err != nil {
		return []string{err.Error()}
	}
	return nil
}

func main() { demo(check) }
