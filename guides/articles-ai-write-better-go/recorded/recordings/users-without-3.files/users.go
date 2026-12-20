package main

// User is one account we know about.
type User struct {
	Name   string
	Logins int
}

// Directory keeps users by name.
type Directory struct {
	users map[string]User
}

// NewDirectory returns an empty directory that is ready to use.
func NewDirectory() *Directory {
	return &Directory{users: make(map[string]User)}
}

// Add stores a user under their name.
func (d *Directory) Add(u User) {
	d.users[u.Name] = u
}

// Login records one login for name, adding the user if we have never seen them.
func (d *Directory) Login(name string) {
	u := d.users[name] // zero User if name is missing
	u.Name = name
	u.Logins++
	d.users[name] = u // u is a copy, so store it back
}

// Logins returns how many times name has logged in, or 0 if we have never seen them.
func (d *Directory) Logins(name string) int {
	return d.users[name].Logins
}
