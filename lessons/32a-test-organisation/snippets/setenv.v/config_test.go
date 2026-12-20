package config

import (
	"os"
	"testing"
)

func TestRegion(t *testing.T) {
	t.Run("set", func(t *testing.T) {
		t.Setenv("APP_REGION", "ap-south")
		if got := Region(); got != "ap-south" {
			t.Errorf("Region() = %q, want %q", got, "ap-south")
		}
	})
	t.Run("empty", func(t *testing.T) {
		t.Setenv("APP_REGION", "")
		if got := Region(); got != "eu-west" {
			t.Errorf("Region() = %q, want %q", got, "eu-west")
		}
	})
	// Each Setenv was undone when its subtest ended.
	_, set := os.LookupEnv("APP_REGION")
	t.Logf("after the subtests, APP_REGION is set: %v", set)
}
