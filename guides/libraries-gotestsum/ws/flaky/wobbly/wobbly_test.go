package wobbly

import (
	"os"
	"testing"
)

// TestSometimes fails the first time it runs and passes the second time.
// A marker file stands in for "the network was slow that time".
func TestSometimes(t *testing.T) {
	const marker = "/tmp/wobbly-marker"
	if _, err := os.Stat(marker); err != nil {
		os.WriteFile(marker, nil, 0o644)
		t.Fatal("timeout talking to the database")
	}
	os.Remove(marker)
}
