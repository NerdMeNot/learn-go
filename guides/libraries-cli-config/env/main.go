// Configuration from the environment with caarlos0/env: struct tags name the
// variables, give defaults and mark what is required.
package main

import (
	"fmt"
	"os"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	Port  int    `env:"APP_PORT" envDefault:"8080"`
	Level string `env:"APP_LEVEL" envDefault:"info"`
	Token string `env:"APP_TOKEN,required"`
}

func main() {
	cfg, err := env.ParseAs[Config]()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Printf("port=%d level=%s token set=%t\n", cfg.Port, cfg.Level, cfg.Token != "")
}
