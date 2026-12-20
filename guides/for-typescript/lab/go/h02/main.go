// The TypeScript habit: JSON.parse throws on bad input, so a bad file stops you.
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
	json.Unmarshal([]byte(`{"host": "example.com", "port": 80a}`), &cfg)
	fmt.Printf("connecting to %q on port %d\n", cfg.Host, cfg.Port)
}
