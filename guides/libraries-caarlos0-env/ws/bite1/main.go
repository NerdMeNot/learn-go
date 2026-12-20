// A token that is "required" still passes when it is set to nothing.
package main

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

type Loose struct {
	Token string `env:"APP_TOKEN,required"`
}

type Strict struct {
	Token string `env:"APP_TOKEN,required,notEmpty"`
}

func main() {
	cases := []struct {
		label string
		vars  map[string]string
	}{
		{"unset", map[string]string{}},
		{"set to nothing", map[string]string{"APP_TOKEN": ""}},
		{"set", map[string]string{"APP_TOKEN": "s3cret"}},
	}
	for _, c := range cases {
		opts := env.Options{Environment: c.vars}
		loose, err := env.ParseAsWithOptions[Loose](opts)
		fmt.Printf("%-15s required:          token set=%-5t err=%v\n", c.label, loose.Token != "", err)
		strict, err := env.ParseAsWithOptions[Strict](opts)
		fmt.Printf("%-15s required,notEmpty: token set=%-5t err=%v\n", c.label, strict.Token != "", err)
	}
}
