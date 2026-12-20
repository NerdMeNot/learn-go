package main

import (
	"fmt"

	"github.com/spf13/cast"
)

func main() {
	replicas := map[string]any{
		"web":    "3",
		"api":    "three",
		"worker": "",
		"cache":  nil,
	}
	for _, name := range []string{"web", "api", "worker", "cache", "cron"} {
		raw := replicas[name]
		n, err := cast.ToIntE(raw)
		fmt.Printf("%-7s %-9s ToInt = %d   ToIntE = (%d, %v)\n", name, fmt.Sprintf("%#v", raw), cast.ToInt(raw), n, err)
	}

	fmt.Println()
	for _, raw := range []any{"true", "T", "1", "yes", "on", ""} {
		b, err := cast.ToBoolE(raw)
		fmt.Printf("ToBoolE(%#v) = (%t, %v)\n", raw, b, err)
	}
}
