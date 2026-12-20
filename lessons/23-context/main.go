package main

import (
	"context"
	"fmt"
	"time"
)

// fetch stands in for a call to a slow service. It gives up as soon as ctx is
// cancelled or its deadline passes.
func fetch(ctx context.Context, name string, took time.Duration) (string, error) {
	select {
	case <-time.After(took):
		return name + ": done", nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func main() {
	// One deadline, 100ms from now, for everything this request does.
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	calls := []struct {
		name string
		took time.Duration
	}{
		{"fast", 10 * time.Millisecond},
		{"slow", 500 * time.Millisecond},
	}
	for _, c := range calls {
		res, err := fetch(ctx, c.name, c.took)
		if err != nil {
			fmt.Println(c.name+":", err)
			continue
		}
		fmt.Println(res)
	}
}
