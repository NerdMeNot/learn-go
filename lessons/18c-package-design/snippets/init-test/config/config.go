// Package config reads the settings from the environment, in init.
package config

import (
	"fmt"
	"os"
	"strconv"
)

// Port is the port to listen on.
var Port int

func init() {
	p, err := strconv.Atoi(os.Getenv("APP_PORT"))
	if err != nil {
		panic(fmt.Sprintf("config: APP_PORT: %v", err))
	}
	Port = p
}

// Addr returns the address to listen on.
func Addr() string { return fmt.Sprintf(":%d", Port) }
