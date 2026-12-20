package users

type User struct {
	Name   string
	Active bool
}

// Deactivate sets Active to false on every user with the given name, in the
// slice itself, and returns how many it changed.
func Deactivate(users []User, name string) int {
	panic("TODO: loop over the indexes, so you change the elements and not copies")
}
