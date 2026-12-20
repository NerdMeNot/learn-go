// testcontainers-go: start a real Redis in Docker for a test, and remove it after.
// Built on this page, not run against Docker: the site's runner has no Docker daemon.
package orders_test

import (
	"testing"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

func TestWithRedis(t *testing.T) {
	testcontainers.SkipIfProviderIsNotHealthy(t)

	ctr, err := testcontainers.Run(t.Context(), "redis:7-alpine",
		testcontainers.WithExposedPorts("6379/tcp"),
		testcontainers.WithWaitStrategy(wait.ForListeningPort("6379/tcp")),
	)
	testcontainers.CleanupContainer(t, ctr)
	if err != nil {
		t.Fatal(err)
	}
	endpoint, err := ctr.Endpoint(t.Context(), "")
	if err != nil {
		t.Fatal(err)
	}
	t.Log("redis is listening on", endpoint)
}
