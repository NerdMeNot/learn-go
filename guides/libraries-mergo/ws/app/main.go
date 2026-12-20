package main

import (
	"fmt"
	"time"

	"dario.cat/mergo"
)

type Limits struct {
	Requests int
	Burst    int
}

type Server struct {
	Host    string
	Port    int
	Timeout time.Duration
	Tags    []string
	Limits  Limits
	Labels  map[string]string
}

func main() {
	defaults := Server{
		Host:    "localhost",
		Port:    8080,
		Timeout: 30 * time.Second,
		Tags:    []string{"default"},
		Limits:  Limits{Requests: 100, Burst: 10},
		Labels:  map[string]string{"env": "dev"},
	}

	// What somebody wrote in their config file: only a few things.
	cfg := Server{
		Port:   9090,
		Tags:   []string{"search", "eu"},
		Limits: Limits{Burst: 50},
		Labels: map[string]string{"team": "search"},
	}

	// Fill the gaps in cfg from defaults. Anything cfg already has stays.
	if err := mergo.Merge(&cfg, defaults); err != nil {
		fmt.Println("merge:", err)
		return
	}
	fmt.Printf("%+v\n", cfg)

	// Now the other way round: env overrides win over what we have.
	fromEnv := Server{Host: "0.0.0.0", Limits: Limits{Requests: 500}}
	if err := mergo.Merge(&cfg, fromEnv, mergo.WithOverride); err != nil {
		fmt.Println("merge:", err)
		return
	}
	fmt.Printf("%+v\n", cfg)

	// A map[string]any, such as decoded JSON, can fill a struct too.
	// Keys are capitalised to find the fields.
	var s Server
	err := mergo.Map(&s, map[string]any{"host": "example.com", "port": 443})
	fmt.Printf("%+v %v\n", s, err)

	// And the same types are required.
	err = mergo.Merge(&cfg, &Limits{Burst: 1})
	fmt.Println(err)
	err = mergo.Merge(cfg, defaults)
	fmt.Println(err)
}
