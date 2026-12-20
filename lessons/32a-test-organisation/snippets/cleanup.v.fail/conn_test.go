package conn

import "testing"

func TestWithDefer(t *testing.T) {
	c := Open()
	defer c.Close() // runs when this function returns: before the parallel subtests run
	for _, q := range []string{"users", "orders"} {
		t.Run(q, func(t *testing.T) {
			t.Parallel()
			if err := c.Query(q); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestWithCleanup(t *testing.T) {
	c := Open()
	t.Cleanup(c.Close) // runs when the test and all its subtests have finished
	for _, q := range []string{"users", "orders"} {
		t.Run(q, func(t *testing.T) {
			t.Parallel()
			if err := c.Query(q); err != nil {
				t.Error(err)
			}
		})
	}
}
