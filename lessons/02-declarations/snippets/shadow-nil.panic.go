package main

import "fmt"

type Config struct {
	Name string
}

func load(path string) (*Config, error) {
	return &Config{Name: path}, nil
}

func setup(path string) *Config {
	var cfg *Config
	if path != "" {
		cfg, err := load(path) // a new cfg, for this block only
		if err != nil {
			fmt.Println("load failed:", err)
			return nil
		}
		fmt.Println("loaded:", cfg.Name)
	}
	return cfg // the outer cfg: still nil
}

func main() {
	cfg := setup("app.toml")
	fmt.Println("name:", cfg.Name)
}
