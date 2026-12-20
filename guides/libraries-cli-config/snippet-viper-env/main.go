// Viper's AutomaticEnv answers v.Get, but Unmarshal only fills the keys Viper
// already knows about: from a default, the config file, a flag or BindEnv.
package main

import (
	"fmt"

	"github.com/spf13/viper"
)

type Config struct {
	Port  int
	Token string
}

func load(name string, v *viper.Viper, extra func(*viper.Viper)) {
	v.SetDefault("port", 8080)
	v.SetEnvPrefix("APP")
	v.AutomaticEnv()
	extra(v)
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		panic(err)
	}
	fmt.Printf("%-24s Get(\"token\") set=%-5t  Unmarshal token set=%t\n", name, v.GetString("token") != "", cfg.Token != "")
}

func main() {
	load("AutomaticEnv only", viper.New(), func(*viper.Viper) {})
	load("+ BindEnv(\"token\")", viper.New(), func(v *viper.Viper) { v.BindEnv("token") })
	load("ExperimentalBindStruct", viper.NewWithOptions(viper.ExperimentalBindStruct()), func(*viper.Viper) {})
}
