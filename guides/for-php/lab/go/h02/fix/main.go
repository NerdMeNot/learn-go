package main

import (
	"encoding/json"
	"fmt"
)

type Config struct {
	Port int `json:"port"`
}

func load(data string) (Config, error) {
	var cfg Config
	if err := json.Unmarshal([]byte(data), &cfg); err != nil {
		return Config{}, fmt.Errorf("load config: %w", err)
	}
	return cfg, nil
}

func main() {
	for _, data := range []string{`{"port": 8080}`, `{"port": 80a}`} {
		cfg, err := load(data)
		if err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Println("port", cfg.Port)
	}
}
