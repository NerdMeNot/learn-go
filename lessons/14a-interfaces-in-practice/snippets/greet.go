package main

import "fmt"

// DB stands in for a real database of users.
type DB struct{ names map[int]string }

func (db *DB) User(id int) (string, error) {
	name, ok := db.names[id]
	if !ok {
		return "", fmt.Errorf("no user %d", id)
	}
	return name, nil
}

func message(db *DB, id int) (string, error) {
	name, err := db.User(id)
	if err != nil {
		return "", fmt.Errorf("welcome: %w", err)
	}
	return "Welcome back, " + name + "!", nil
}

func main() {
	db := &DB{names: map[int]string{1: "Ana", 2: "Bo"}}
	fmt.Println(message(db, 2))
	fmt.Println(message(db, 9))
}
