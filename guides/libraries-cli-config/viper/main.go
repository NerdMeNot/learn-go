// Configuration with Viper: defaults, config.json, APP_* environment variables and
// pflag flags, unmarshalled into a struct.
package main

import (
	"fmt"
	"os"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

type Config struct {
	Port  int
	Level string
	Token string
}

func main() {
	v := viper.New()
	v.SetDefault("port", 8080)
	v.SetDefault("level", "info")

	v.SetConfigFile("config.json")
	if err := v.ReadInConfig(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	v.SetEnvPrefix("APP") // APP_PORT, APP_LEVEL, APP_TOKEN
	v.AutomaticEnv()

	fl := pflag.NewFlagSet("app", pflag.ExitOnError)
	fl.Int("port", 8080, "port to listen on")
	fl.String("level", "info", "log level")
	fl.Parse(os.Args[1:])
	v.BindPFlags(fl)

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Printf("port=%d level=%s token set=%t\n", cfg.Port, cfg.Level, cfg.Token != "")
}
