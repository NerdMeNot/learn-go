package main

import (
	"encoding/json"
	"fmt"
)

type Config struct {
	Port int `json:"port"`
}

func load(body []byte) (*Config, error) {
	cfg := &Config{Port: 8080}
	err := json.Unmarshal(body, &cfg) // &cfg is a **Config
	return cfg, err
}

func main() {
	cfg, err := load([]byte(`{"port": 9000}`))
	fmt.Println("port:", cfg.Port, err)

	cfg, err = load([]byte(`null`)) // valid JSON
	fmt.Println("err:", err)
	fmt.Println("port:", cfg.Port)
}
