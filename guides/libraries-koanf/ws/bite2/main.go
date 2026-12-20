// The environment provider and key names: APP_TOKEN with and without a TransformFunc.
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/knadh/koanf/providers/env/v2"
	"github.com/knadh/koanf/v2"
)

type Config struct {
	Token string `koanf:"token"`
}

func main() {
	os.Setenv("APP_TOKEN", "s3cret")

	plain := koanf.New(".")
	if err := plain.Load(env.Provider(".", env.Opt{Prefix: "APP_"}), nil); err != nil {
		fmt.Println("error:", err)
		return
	}
	var a Config
	plain.Unmarshal("", &a)
	fmt.Printf("no TransformFunc:   keys=%v  token set=%t\n", plain.Keys(), a.Token != "")

	toKey := func(key, value string) (string, any) {
		return strings.ToLower(strings.TrimPrefix(key, "APP_")), value
	}
	named := koanf.New(".")
	if err := named.Load(env.Provider(".", env.Opt{Prefix: "APP_", TransformFunc: toKey}), nil); err != nil {
		fmt.Println("error:", err)
		return
	}
	var b Config
	named.Unmarshal("", &b)
	fmt.Printf("with TransformFunc: keys=%v  token set=%t\n", named.Keys(), b.Token != "")
}
