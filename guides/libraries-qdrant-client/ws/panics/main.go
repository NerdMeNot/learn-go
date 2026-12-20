package main

import (
	"fmt"
	"time"

	"github.com/qdrant/go-client/qdrant"
)

func main() {
	meta := map[string]any{
		"title":     "Feeding a fussy cat",
		"published": time.Date(2026, time.December, 18, 9, 0, 0, 0, time.UTC),
	}

	// TryValueMap says no with an error.
	_, err := qdrant.TryValueMap(meta)
	fmt.Println("TryValueMap:", err)

	// NewValueMap, the one in the README, says no with a panic.
	fmt.Println("NewValueMap:")
	payload := qdrant.NewValueMap(meta)
	fmt.Println(len(payload), "fields")
}
