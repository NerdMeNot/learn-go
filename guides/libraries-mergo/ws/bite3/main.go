package main

import (
	"fmt"

	"dario.cat/mergo"
)

type Pool struct{ Max int }

type Config struct {
	Hosts  []string
	Pool   *Pool
	Labels map[string]string
}

var defaults = Config{
	Hosts:  []string{"a.example.com", "b.example.com"},
	Pool:   &Pool{Max: 10},
	Labels: map[string]string{"env": "dev"},
}

func main() {
	var cfg Config
	mergo.Merge(&cfg, defaults)

	cfg.Hosts[0] = "changed.example.com"
	cfg.Pool.Max = 99
	cfg.Labels["env"] = "prod"

	fmt.Println("cfg:     ", cfg.Hosts, *cfg.Pool, cfg.Labels)
	fmt.Println("defaults:", defaults.Hosts, *defaults.Pool, defaults.Labels)
}
