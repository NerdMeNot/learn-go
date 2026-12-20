package user

import "errors"

type User struct {
	Name string
	Age  int
}

// Parse reads "name,age". It is not written yet.
func Parse(s string) (User, error) {
	return User{}, errors.New("not implemented")
}
