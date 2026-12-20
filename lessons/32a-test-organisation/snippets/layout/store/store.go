// Package store keeps notes in memory.
package store

// Store holds notes by name.
type Store struct{ notes map[string]string }

// New returns an empty Store.
func New() *Store { return &Store{notes: map[string]string{}} }

// Put saves a note.
func (s *Store) Put(name, text string) { s.notes[name] = text }

// Get returns a note and whether it exists.
func (s *Store) Get(name string) (string, bool) {
	text, ok := s.notes[name]
	return text, ok
}
