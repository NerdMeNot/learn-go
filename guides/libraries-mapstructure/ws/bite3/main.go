package main

import (
	"fmt"
	"log"

	"github.com/go-viper/mapstructure/v2"
)

type Server struct {
	Host string `mapstructure:"host"`
	Port int    `mapstructure:"port"`
	TLS  bool   `mapstructure:"tls"`
}

type Config struct {
	Servers []Server          `mapstructure:"servers"`
	Labels  map[string]string `mapstructure:"labels"`
}

func defaults() Config {
	return Config{
		Servers: []Server{
			{Host: "a.example", Port: 8443, TLS: true},
			{Host: "b.example", Port: 8443, TLS: true},
		},
		Labels: map[string]string{"team": "core", "env": "dev"},
	}
}

func main() {
	file := map[string]any{
		"servers": []any{map[string]any{"host": "c.example"}},
		"labels":  map[string]any{"env": "prod"},
	}

	cfg := defaults()
	if err := mapstructure.Decode(file, &cfg); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Decode:      %+v\n", cfg)

	cfg = defaults()
	dec, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
		ZeroFields: true,
		Result:     &cfg,
	})
	if err != nil {
		log.Fatal(err)
	}
	if err := dec.Decode(file); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("ZeroFields:  %+v\n", cfg)
}
