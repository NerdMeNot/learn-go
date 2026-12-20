package main

import "fmt"

type DB struct{ names map[int]string }

func (db *DB) User(id int) (string, error) { return db.names[id], nil }

func message(db *DB, id int) (string, error) {
	name, err := db.User(id)
	return "Welcome back, " + name + "!", err
}

// A pretend database: a map with the same User method.
type fakeUsers map[int]string

func (f fakeUsers) User(id int) (string, error) { return f[id], nil }

func main() {
	fmt.Println(message(fakeUsers{7: "Zoë"}, 7))
}
