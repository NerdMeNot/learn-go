// Configuration with koanf: each source is a provider loaded in order (later
// loads win), and each file format is a parser you import.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/knadh/koanf/parsers/json"
	"github.com/knadh/koanf/providers/basicflag"
	"github.com/knadh/koanf/providers/confmap"
	"github.com/knadh/koanf/providers/env/v2"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

type Config struct {
	Port  int    `koanf:"port"`
	Level string `koanf:"level"`
	Token string `koanf:"token"`
}

func main() {
	k := koanf.New(".")
	fail := func(err error) {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	defaults := confmap.Provider(map[string]any{"port": 8080, "level": "info"}, ".")
	if err := k.Load(defaults, nil); err != nil {
		fail(err)
	}
	if err := k.Load(file.Provider("config.json"), json.Parser()); err != nil {
		fail(err)
	}
	// APP_PORT -> port, APP_TOKEN -> token.
	toKey := func(key, value string) (string, any) {
		return strings.ToLower(strings.TrimPrefix(key, "APP_")), value
	}
	if err := k.Load(env.Provider(".", env.Opt{Prefix: "APP_", TransformFunc: toKey}), nil); err != nil {
		fail(err)
	}

	fl := flag.NewFlagSet("app", flag.ExitOnError)
	fl.Int("port", 8080, "port to listen on")
	fl.String("level", "info", "log level")
	fl.Parse(os.Args[1:])
	if err := k.Load(basicflag.Provider(fl, ".", &basicflag.Opt{KeyMap: k}), nil); err != nil {
		fail(err)
	}

	var cfg Config
	if err := k.Unmarshal("", &cfg); err != nil {
		fail(err)
	}
	fmt.Printf("port=%d level=%s token set=%t\n", cfg.Port, cfg.Level, cfg.Token != "")
}
