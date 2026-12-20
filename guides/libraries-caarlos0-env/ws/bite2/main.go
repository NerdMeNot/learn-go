// A field the package cannot see is skipped without a word.
package main

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	Port  int    `env:"APP_PORT"`
	level string `env:"APP_LEVEL"`
	Host  string
}

func main() {
	vars := map[string]string{"APP_PORT": "9090", "APP_LEVEL": "debug", "HOST": "db.internal"}

	cfg, err := env.ParseAsWithOptions[Config](env.Options{Environment: vars})
	fmt.Printf("default:               port=%d level=%q host=%q err=%v\n", cfg.Port, cfg.level, cfg.Host, err)

	cfg, err = env.ParseAsWithOptions[Config](env.Options{Environment: vars, UseFieldNameByDefault: true})
	fmt.Printf("UseFieldNameByDefault: port=%d level=%q host=%q err=%v\n", cfg.Port, cfg.level, cfg.Host, err)
}
