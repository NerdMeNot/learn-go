package main

import (
	"fmt"

	"github.com/valyala/fastjson"
)

func main() {
	events := []string{
		`{"type":"signup","user":{"email":"ada@example.com"},"tags":["beta"]}`,
		`{"type":"payment","user":{"email":"bo@example.com"},"cents":1250}`,
		`{"type":"signup","user":{"email":`,
	}

	var p fastjson.Parser // reused for every event
	for _, raw := range events {
		v, err := p.Parse(raw)
		if err != nil {
			fmt.Println("bad event:", err)
			continue
		}
		email := v.GetStringBytes("user", "email")
		switch string(v.GetStringBytes("type")) {
		case "signup":
			fmt.Printf("welcome %s, first tag %s\n", email, v.GetStringBytes("tags", "0"))
		case "payment":
			fmt.Printf("%s paid %d cents\n", email, v.GetInt("cents"))
		}
	}
}
