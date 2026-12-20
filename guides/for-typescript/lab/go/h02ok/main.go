// The Go way: an error is a return value; check it.
package main

import (
	"encoding/json"
	"fmt"
)

type Config struct {
	Host string
	Port int
}

func main() {
	var cfg Config
	err := json.Unmarshal([]byte(`{"host": "example.com", "port": 80a}`), &cfg)
	if err != nil {
		fmt.Println("bad config:", err)
		return
	}
	fmt.Printf("connecting to %q on port %d\n", cfg.Host, cfg.Port)
}
