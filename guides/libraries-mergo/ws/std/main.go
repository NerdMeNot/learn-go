package main

import (
	"encoding/json"
	"fmt"
)

type Settings struct {
	Name    string
	Retries int
	TLS     bool
}

func main() {
	// Start from the defaults, then let the file speak.
	cfg := Settings{Name: "service", Retries: 3, TLS: true}

	file := []byte(`{"Name": "batch", "Retries": 0, "TLS": false}`)
	if err := json.Unmarshal(file, &cfg); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("%+v\n", cfg)

	// A file that says less leaves the rest alone.
	cfg = Settings{Name: "service", Retries: 3, TLS: true}
	if err := json.Unmarshal([]byte(`{"Name": "batch"}`), &cfg); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("%+v\n", cfg)
}
