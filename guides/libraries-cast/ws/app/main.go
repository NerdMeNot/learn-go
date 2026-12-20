package main

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cast"
)

type Port string

func main() {
	data := `{"port": "8080", "workers": 4, "debug": "true", "ratio": 2.9}`

	var cfg map[string]any
	if err := json.Unmarshal([]byte(data), &cfg); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Printf("port:    %#v -> %d\n", cfg["port"], cast.ToInt(cfg["port"]))
	fmt.Printf("workers: %#v -> %q\n", cfg["workers"], cast.ToString(cfg["workers"]))
	fmt.Printf("debug:   %#v -> %t\n", cfg["debug"], cast.ToBool(cfg["debug"]))
	fmt.Printf("ratio:   %#v -> %d\n", cfg["ratio"], cast.ToInt(cfg["ratio"]))

	// The generic form, and a named string type.
	fmt.Println(cast.To[int]("12") + 1)
	fmt.Println(cast.ToInt(Port("9090")))

	// A JSON string is accepted where a map is wanted.
	m, err := cast.ToStringMapE(`{"region": "eu", "replicas": 3}`)
	fmt.Println(m, err)

	// And what does a failure look like?
	n, err := cast.ToIntE("eight")
	fmt.Println(n, err)
}
