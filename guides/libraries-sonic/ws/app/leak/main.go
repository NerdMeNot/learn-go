// A login request with "age" sent as a string, and the error each decoder gives you to log.
package main

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/bytedance/sonic"
	"github.com/bytedance/sonic/decoder"
)

type signup struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Age      int    `json:"age"`
}

// safe describes a sonic decoding error without quoting the input.
func safe(err error) string {
	var mismatch *decoder.MismatchTypeError
	var syntax decoder.SyntaxError
	switch {
	case errors.As(err, &mismatch):
		return fmt.Sprintf("wrong type for %s at byte %d", mismatch.Type, mismatch.Pos)
	case errors.As(err, &syntax):
		return fmt.Sprintf("syntax error at byte %d", syntax.Pos)
	}
	return "could not decode JSON"
}

func main() {
	body := []byte(`{"email":"ada@example.com","password":"hunter2","age":"36"}`)
	var s signup

	err := json.Unmarshal(body, &s)
	fmt.Printf("encoding/json\n  bad signup: %v\n\n", err)

	err = sonic.Unmarshal(body, &s)
	fmt.Printf("sonic.Unmarshal\n  bad signup: %v\n\n", err)

	err = sonic.ConfigStd.Unmarshal(body, &s)
	fmt.Printf("sonic.ConfigStd.Unmarshal\n  bad signup: %v\n\n", err)

	fmt.Printf("sonic.ConfigStd.Unmarshal, logged through safe()\n  bad signup: %s\n", safe(err))
}
