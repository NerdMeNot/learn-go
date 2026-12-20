package main

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/go-viper/mapstructure/v2"
)

type Event struct {
	Name  string
	At    time.Time
	Until *time.Time
}

func main() {
	at := time.Date(2026, time.December, 18, 9, 0, 0, 0, time.UTC)
	ev := Event{Name: "standup", At: at, Until: &at}

	var m map[string]any
	if err := mapstructure.Decode(ev, &m); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("mapstructure: %v\n", m)

	b, err := json.Marshal(ev)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("encoding/json: %s\n", b)
}
