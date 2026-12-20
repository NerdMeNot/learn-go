// Package registry keeps named transforms, the way database/sql keeps drivers,
// but in a value the caller owns instead of a package-level map.
package registry

import "errors"

// Transform changes a string.
type Transform func(string) string

// ErrUnknown is returned by Lookup for a name nobody registered.
var ErrUnknown = errors.New("unknown transform")

// Registry maps names to transforms. Make one with New.
type Registry struct {
	transforms map[string]Transform
}

// New returns an empty registry.
func New() *Registry {
	panic("TODO: make the map, so Register can write to it")
}

// Register adds t under name. Like sql.Register, it panics if t is nil or
// if name is already registered: both are bugs in the program, not input.
func (r *Registry) Register(name string, t Transform) {
	panic("TODO: panic on nil and on a duplicate name, then store t")
}

// Lookup returns the transform registered under name, or an error that
// wraps ErrUnknown and names the transform.
func (r *Registry) Lookup(name string) (Transform, error) {
	panic("TODO: return the transform, or fmt.Errorf with %w and the name")
}
