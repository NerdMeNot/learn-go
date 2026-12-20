// Flag defaults and a config file: the same flags loaded with and without KeyMap.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/knadh/koanf/parsers/json"
	"github.com/knadh/koanf/providers/basicflag"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

// load reads config.json (port 8000), then the flags. The user passed no flags.
func load(withKeyMap bool) int {
	k := koanf.New(".")
	if err := k.Load(file.Provider("config.json"), json.Parser()); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	fl := flag.NewFlagSet("app", flag.ContinueOnError)
	fl.Int("port", 8080, "port to listen on")
	fl.Parse(nil)

	opt := &basicflag.Opt{}
	if withKeyMap {
		opt.KeyMap = k
	}
	if err := k.Load(basicflag.Provider(fl, ".", opt), nil); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	return k.Int("port")
}

func main() {
	fmt.Println("config.json says port 8000, and no --port flag was passed")
	fmt.Println("basicflag without KeyMap: port =", load(false))
	fmt.Println("basicflag with KeyMap:    port =", load(true))
}
