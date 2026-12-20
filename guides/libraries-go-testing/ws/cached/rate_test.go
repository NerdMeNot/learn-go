package cached

import (
	"os"
	"strings"
	"testing"
)

// The settings file lives outside the project.
func TestTaxRate(t *testing.T) {
	b, err := os.ReadFile("/tmp/tax-rate")
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(string(b)); got != "20" {
		t.Errorf("tax rate = %s, want 20", got)
	}
}
