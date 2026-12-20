package main

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/go-viper/mapstructure/v2"
)

type Server struct {
	Host string `mapstructure:"host"`
	Port int    `mapstructure:"port"`
}

type Config struct {
	Name        string         `mapstructure:"name"`
	Server      Server         `mapstructure:"server"`
	ReadTimeout time.Duration  `mapstructure:"read_timeout"`
	Tags        []string       `mapstructure:"tags"`
	Extra       map[string]any `mapstructure:",remain"`
}

const raw = `{
  "name": "api",
  "server": {"host": "0.0.0.0", "port": 8080},
  "read_timeout": "30s",
  "tags": ["blue", "eu"],
  "owner": "platform"
}`

func main() {
	// Something that reads JSON without knowing the shape gives you a map.
	var m map[string]any
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("port inside the map is a %T\n\n", m["server"].(map[string]any)["port"])

	// The first try: plain Decode.
	var cfg Config
	err := mapstructure.Decode(m, &cfg)
	fmt.Println("plain Decode:", err)

	// A decoder with a hook that knows how to read "30s".
	dec, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
		DecodeHook: mapstructure.StringToTimeDurationHookFunc(),
		Result:     &cfg,
	})
	if err != nil {
		log.Fatal(err)
	}
	if err := dec.Decode(m); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("\nwith the hook:\n%+v\n", cfg)

	// And back: a struct into a map.
	var out map[string]any
	if err := mapstructure.Decode(cfg, &out); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("\nback to a map:\n%v\n", out)
}
