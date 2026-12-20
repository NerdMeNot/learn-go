package main

import "fmt"

type DB struct{ names map[int]string }

func (db *DB) User(id int) (string, error) { return db.names[id], nil }

type fakeUsers map[int]string

func (f fakeUsers) User(id int) (string, error) { return f[id], nil }

// users is everything message needs, and nothing more.
type users interface {
	User(id int) (string, error)
}

func message(u users, id int) (string, error) {
	name, err := u.User(id)
	return "Welcome back, " + name + "!", err
}

func main() {
	db := &DB{names: map[int]string{2: "Bo"}}
	fmt.Println(message(db, 2))
	fmt.Println(message(fakeUsers{7: "Zoë"}, 7))
}
