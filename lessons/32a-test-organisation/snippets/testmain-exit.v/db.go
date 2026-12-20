package db

// Server stands in for something slow to start: a database, a container, a compiled helper.
type Server struct{ Up bool }

// Start starts it.
func Start() *Server { return &Server{Up: true} }

// Stop stops it.
func (s *Server) Stop() { s.Up = false }
