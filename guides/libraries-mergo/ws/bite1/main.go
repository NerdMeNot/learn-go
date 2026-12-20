package main

import (
	"fmt"

	"dario.cat/mergo"
)

type Settings struct {
	Name    string
	Retries int
	TLS     bool
}

func main() {
	defaults := Settings{Name: "service", Retries: 3, TLS: true}

	// Somebody wrote retries: 0 and tls: false on purpose.
	user := Settings{Name: "batch", Retries: 0, TLS: false}

	a := user
	mergo.Merge(&a, defaults)
	fmt.Printf("defaults fill the gaps:     %+v\n", a)

	b := defaults
	mergo.Merge(&b, user, mergo.WithOverride)
	fmt.Printf("user overrides defaults:    %+v\n", b)

	// The option for this overwrites with empty values, but all of them.
	// This user never mentioned a name.
	quiet := Settings{Retries: 0, TLS: false}
	c := defaults
	mergo.Merge(&c, quiet, mergo.WithOverwriteWithEmptyValue)
	fmt.Printf("overwrite with empty value: %+v\n", c)
}
