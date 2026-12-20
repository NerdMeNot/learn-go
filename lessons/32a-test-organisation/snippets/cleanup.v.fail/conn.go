package conn

import "errors"

// Conn stands in for a connection that tests open and must close.
type Conn struct{ closed bool }

// Open opens one.
func Open() *Conn { return &Conn{} }

// Close closes it.
func (c *Conn) Close() { c.closed = true }

// Query fails once the connection is closed.
func (c *Conn) Query(q string) error {
	if c.closed {
		return errors.New("query " + q + ": connection closed")
	}
	return nil
}
