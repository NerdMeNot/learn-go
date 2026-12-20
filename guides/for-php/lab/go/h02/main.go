package main

import (
	"encoding/json"
	"fmt"
)

type Config struct {
	Port int `json:"port"`
}

func main() {
	var cfg Config
	json.Unmarshal([]byte(`{"port": 80a}`), &cfg) // the error result is dropped
	fmt.Println("port", cfg.Port)
}
