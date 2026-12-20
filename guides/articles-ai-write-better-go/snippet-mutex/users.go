package main

import "sync"

// User is one account we know about.
type User struct {
	Name   string
	Logins int
}

// Directory keeps users by name.
type Directory struct {
	mu    sync.Mutex // whoever holds this is the only one touching users
	users map[string]User
}

// NewDirectory returns an empty directory that is ready to use.
func NewDirectory() *Directory {
	return &Directory{users: make(map[string]User)}
}

// Add stores a user under their name.
func (d *Directory) Add(u User) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.users[u.Name] = u
}

// Login bumps name's login count by one, adding the user if we have never seen them.
func (d *Directory) Login(name string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	u := d.users[name] // a copy; the zero User if name is new
	u.Name = name
	u.Logins++
	d.users[name] = u // store the updated copy back
}

// Logins returns how many times name has logged in, or 0 if we have never seen them.
func (d *Directory) Logins(name string) int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.users[name].Logins
}
