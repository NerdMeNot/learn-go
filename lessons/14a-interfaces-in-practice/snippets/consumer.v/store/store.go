// Package store stands in for a database package. It returns a concrete
// type, *DB, and declares no interfaces at all.
package store

import "fmt"

type DB struct{ users map[int]string }

func Open() *DB { return &DB{users: map[int]string{1: "Ana", 2: "Bo"}} }

func (db *DB) User(id int) (string, error) {
	name, ok := db.users[id]
	if !ok {
		return "", fmt.Errorf("user %d not found", id)
	}
	return name, nil
}

func (db *DB) AddUser(id int, name string) { db.users[id] = name }

func (db *DB) DeleteUser(id int) { delete(db.users, id) }

func (db *DB) Close() error { return nil }
