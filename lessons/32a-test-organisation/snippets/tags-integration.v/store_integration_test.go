//go:build integration

package store

import "testing"

// Built only with -tags=integration: in real code this would talk to a real database.
func TestAgainstDatabase(t *testing.T) {
	t.Log("connecting to the test database...")
}
