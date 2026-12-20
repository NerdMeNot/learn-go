package config

import (
	"encoding/json"
	"io"
)

type Config struct {
	Host string `json:"host"`
	Port int    `json:"port"`
}

// Load reads a JSON config from r. Fields the JSON leaves out keep their
// defaults: Host "localhost", Port 8080. A key Config does not have (a typo
// such as "prot") is an error, not something to skip.
func Load(r io.Reader) (Config, error) {
	cfg := Config{Host: "localhost", Port: 8080}
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
