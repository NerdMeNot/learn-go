// A database row becomes an API response. copier matches fields by name (ignoring case)
// and can call a method on the source whose name matches a field in the destination.
package main

import (
	"fmt"
	"strings"

	"github.com/jinzhu/copier"
)

type User struct {
	ID           int
	Name         string
	Email        string
	PasswordHash string
}

// Initials is a method, and UserResponse has a field with the same name.
func (u User) Initials() string {
	var letters []string
	for _, word := range strings.Fields(u.Name) {
		letters = append(letters, word[:1])
	}
	return strings.Join(letters, "")
}

type UserResponse struct {
	Id       int
	Name     string
	Email    string
	Initials string
}

func main() {
	user := User{ID: 7, Name: "Ada Lovelace", Email: "ada@example.com", PasswordHash: "$2a$10$abc"}

	var one UserResponse
	err := copier.Copy(&one, &user)
	fmt.Printf("%+v  err=%v\n", one, err)

	users := []User{user, {ID: 8, Name: "Alan Turing", Email: "alan@example.com"}}
	var all []UserResponse
	err = copier.Copy(&all, &users)
	fmt.Printf("%+v  err=%v\n", all, err)
}
