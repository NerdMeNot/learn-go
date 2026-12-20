// Package welcome is the consumer. It declares the one method it needs
// from a database, here, beside the code that uses it.
package welcome

import "fmt"

type users interface {
	User(id int) (string, error)
}

func Message(u users, id int) (string, error) {
	name, err := u.User(id)
	if err != nil {
		return "", fmt.Errorf("welcome: %w", err)
	}
	return "Welcome back, " + name + "!", nil
}
