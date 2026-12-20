package main

import (
	"fmt"

	"github.com/go-viper/mapstructure/v2"
	"github.com/jinzhu/copier"
	"github.com/spf13/cast"
)

type Server struct {
	Host string
	Port int
}

type ServerView struct {
	Host string
	Port int
	Note string
}

func main() {
	// mapstructure: a map[string]any (decoded JSON, say) into a struct.
	var s Server
	err := mapstructure.Decode(map[string]any{"host": "example.com", "port": 443}, &s)
	fmt.Printf("mapstructure: %+v %v\n", s, err)

	// copier: copy fields between two different struct types.
	var v ServerView
	err = copier.Copy(&v, &s)
	fmt.Printf("copier:       %+v %v\n", v, err)

	// cast: whatever you were given, as the type you wanted.
	n, err := cast.ToIntE("8080")
	fmt.Printf("cast:         %d %v\n", n, err)
	n, err = cast.ToIntE("eight")
	fmt.Printf("cast:         %d %v\n", n, err)
}
