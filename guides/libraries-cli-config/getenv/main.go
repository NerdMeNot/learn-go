// Configuration with only the standard library: defaults, then config.json, then
// APP_* environment variables, then flags. Each later source wins.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"strconv"
)

type Config struct {
	Port  int    `json:"port"`
	Level string `json:"level"`
	Token string `json:"-"` // a secret: from the environment only
}

func load(args []string) (Config, error) {
	cfg := Config{Port: 8080, Level: "info"}

	data, err := os.ReadFile("config.json")
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return cfg, err
	}
	if err == nil {
		if err := json.Unmarshal(data, &cfg); err != nil {
			return cfg, fmt.Errorf("config.json: %w", err)
		}
	}

	if v, ok := os.LookupEnv("APP_PORT"); ok {
		n, err := strconv.Atoi(v)
		if err != nil {
			return cfg, fmt.Errorf("APP_PORT: %w", err)
		}
		cfg.Port = n
	}
	if v, ok := os.LookupEnv("APP_LEVEL"); ok {
		cfg.Level = v
	}
	cfg.Token = os.Getenv("APP_TOKEN")

	// Flags last, and only the ones given: a flag's default must not undo the file or env.
	fl := flag.NewFlagSet("app", flag.ExitOnError)
	port := fl.Int("port", cfg.Port, "port to listen on")
	level := fl.String("level", cfg.Level, "log level")
	fl.Parse(args)
	cfg.Port, cfg.Level = *port, *level
	return cfg, nil
}

func main() {
	cfg, err := load(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Printf("port=%d level=%s token set=%t\n", cfg.Port, cfg.Level, cfg.Token != "")
}
