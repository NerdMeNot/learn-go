package config

import "io"

type Config struct {
	Host string `json:"host"`
	Port int    `json:"port"`
}

// Load reads a JSON config from r. Fields the JSON leaves out keep their
// defaults: Host "localhost", Port 8080. A key Config does not have (a typo
// such as "prot") is an error, not something to skip.
func Load(r io.Reader) (Config, error) {
	panic("TODO: start from the defaults, then json.NewDecoder(r) with DisallowUnknownFields, and Decode into &cfg")
}
