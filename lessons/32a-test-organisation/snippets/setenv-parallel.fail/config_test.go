package config

import "testing"

func TestRegion(t *testing.T) {
	t.Parallel()                       // run beside the package's other parallel tests...
	t.Setenv("APP_REGION", "ap-south") // ...while changing the whole process's environment
	if got := Region(); got != "ap-south" {
		t.Errorf("Region() = %q, want %q", got, "ap-south")
	}
}
