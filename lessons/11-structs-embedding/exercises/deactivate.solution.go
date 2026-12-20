package users

type User struct {
	Name   string
	Active bool
}

// Deactivate sets Active to false on every user with the given name, in the
// slice itself, and returns how many it changed.
func Deactivate(users []User, name string) int {
	n := 0
	for i := range users {
		if users[i].Name == name && users[i].Active {
			users[i].Active = false
			n++
		}
	}
	return n
}
